package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"sora-agent-studio/core/internal/analysis"
	"sora-agent-studio/core/internal/connections"
	"sora-agent-studio/core/internal/converter"
	"sora-agent-studio/core/internal/crypto"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/internal/embedding"
	"sora-agent-studio/core/internal/files"
	"sora-agent-studio/core/internal/history"
	"sora-agent-studio/core/internal/llm"
	"sora-agent-studio/core/internal/parser"
	"sora-agent-studio/core/internal/settings"
	"sora-agent-studio/core/internal/webcrawl"
	"sora-agent-studio/core/pkg/events"
	"sora-agent-studio/core/pkg/types"
)

// App struct
type App struct {
	app           *application.App
	db            *sql.DB
	connections   *connections.Repository
	history       *history.Repository
	settings      *settings.Repository
	files         *files.Repository
	embedding     *embedding.Repository
	webcrawl      *webcrawl.Repository
	windowHidden  atomic.Bool
	replyNotifier ReplyNotifier
}

// ReplyNotifier (T-04) nhận thông báo khi 1 câu trả lời đã hoàn tất hẳn lúc cửa sổ đang ẩn
// — dùng để gửi OS notification (T-05). Không set (nil) thì không có gì xảy ra.
type ReplyNotifier func(conversationID int64, preview string)

// SetWindowHidden (T-04) cập nhật trạng thái ẩn/hiện cửa sổ, gọi từ callback tray/window
// thật (main.go) mỗi khi cửa sổ bị ẩn xuống khay hoặc được khôi phục lại.
func (a *App) SetWindowHidden(hidden bool) {
	a.windowHidden.Store(hidden)
}

// SetReplyNotifier (T-04) đăng ký hàm nhận thông báo câu trả lời hoàn tất lúc cửa sổ ẩn.
func (a *App) SetReplyNotifier(fn ReplyNotifier) {
	a.replyNotifier = fn
}

// notifyIfHidden (T-04) phát tín hiệu nội bộ qua replyNotifier nếu cửa sổ đang ẩn.
func (a *App) notifyIfHidden(conversationID int64, content string) {
	if !a.windowHidden.Load() || a.replyNotifier == nil {
		return
	}
	// T-07: tuỳ chọn bật/tắt trong Cài đặt — thiếu/rỗng (chưa cấu hình) mặc định là bật.
	if enabled, _ := a.settings.Get("notifications_enabled"); enabled == "false" {
		return
	}
	a.replyNotifier(conversationID, previewText(content, 120))
}

// previewText cắt content còn tối đa maxRunes ký tự (an toàn UTF-8), thêm "..." nếu bị cắt.
func previewText(content string, maxRunes int) string {
	runes := []rune(content)
	if len(runes) <= maxRunes {
		return content
	}
	return string(runes[:maxRunes]) + "..."
}

// NewApp creates a new App application struct
func NewApp(app *application.App) *App {
	return &App{app: app}
}

// ServiceStartup opens the database once the Wails app is running.
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	dbPath, err := appDBPath()
	if err != nil {
		println("Error (db path):", err.Error())
		return nil
	}

	db, err := database.Open(dbPath)
	if err != nil {
		println("Error (open db):", err.Error())
		return nil
	}

	if err := database.Migrate(db); err != nil {
		println("Error (migrate db):", err.Error())
		return nil
	}

	keyPath, err := appMasterKeyPath()
	if err != nil {
		println("Error (master key path):", err.Error())
		return nil
	}
	masterKey, err := crypto.LoadOrCreateMasterKey(keyPath)
	if err != nil {
		println("Error (master key):", err.Error())
		return nil
	}
	cipher, err := crypto.NewCipher(masterKey)
	if err != nil {
		println("Error (cipher):", err.Error())
		return nil
	}

	a.db = db
	a.connections = connections.New(db, cipher)
	a.history = history.New(db)
	a.settings = settings.New(db)
	a.files = files.New(db)
	a.embedding = embedding.New(db)
	a.webcrawl = webcrawl.New(db)

	// L-01: bật log request/response gửi LLM (thư mục con "logs" cạnh app.db) — lỗi chỉ cảnh
	// báo ra console, không chặn app khởi động vì logging chỉ phục vụ debug, không phải tính
	// năng cốt lõi.
	if storageDir, err := appStorageDir(); err == nil {
		if err := llm.SetLogDir(filepath.Join(storageDir, "logs")); err != nil {
			println("Cảnh báo (log LLM):", err.Error())
		}
	} else {
		println("Cảnh báo (log LLM, thư mục storage):", err.Error())
	}

	return nil
}

// webCrawlCacheTTL là thời gian cache hợp lệ cho nội dung đã crawl (K-05).
const webCrawlCacheTTL = 6 * time.Hour

// crawlURL tải trang và trích Markdown, package-level var để test swap (giống fetchClient
// ở internal/webcrawl) thay vì phải mock mạng/SSRF thật.
// minCrawledContentLen là ngưỡng tối thiểu (ký tự) để coi nội dung trích được là hợp lệ (K-08) —
// trang SPA (React/Vue render bằng JS) có HTML thô gần rỗng, trích ra gần như không có gì.
const minCrawledContentLen = 200

var crawlURL = func(rawURL string) (title, md string, err error) {
	res, err := webcrawl.Fetch(context.Background(), rawURL)
	if err != nil {
		return "", "", err
	}
	return extractCrawledMarkdown(res.Body)
}

// extractCrawledMarkdown trích Markdown từ HTML thô rồi áp ngưỡng nội dung tối thiểu (K-08) —
// tách riêng khỏi crawlURL để test được bằng HTML mẫu, không cần network thật.
func extractCrawledMarkdown(htmlBody []byte) (title, md string, err error) {
	title, md, err = webcrawl.ExtractMarkdown(string(htmlBody))
	if err != nil {
		return "", "", err
	}
	if len(md) < minCrawledContentLen {
		return "", "", fmt.Errorf("trang này cần JavaScript để hiển thị nội dung, không crawl được")
	}
	return title, md, nil
}

// buildURLContextMessages lấy nội dung trang (K-02+K-03, qua cache K-04) cho url trong câu
// hỏi, bọc theo khối chống prompt-injection giống buildFileContextMessages (K-05). Trả thêm
// *types.CrawledPage để SendMessage gắn vào ChatReply, cho FE hiện lại nội dung đã lấy (K-06).
func (a *App) buildURLContextMessages(url string) ([]llm.ChatMessage, *types.CrawledPage, error) {
	a.emitProcessingStep("Đang tải nội dung trang web", types.ProcessingStepDoing)
	title, md, err := a.webcrawl.GetOrCrawl(url, webCrawlCacheTTL, func() (string, string, error) {
		return crawlURL(url)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("lấy nội dung trang %q thất bại: %w", url, err)
	}
	a.emitProcessingStep("Đang tải nội dung trang web", types.ProcessingStepDone)

	content := md
	if title != "" {
		content = title + "\n\n" + md
	}
	msgs := []llm.ChatMessage{
		{Role: "user", Content: analysis.BuildReferenceBlock(url, "", content)},
	}
	page := &types.CrawledPage{URL: url, Title: title, Content: md}
	return msgs, page, nil
}

// ListConnections trả về toàn bộ kết nối model đã lưu.
func (a *App) ListConnections() ([]types.ModelConnection, error) {
	return a.connections.List()
}

// SaveConnection tạo mới (conn.ID == 0) hoặc cập nhật kết nối model, trả về bản ghi đã lưu.
func (a *App) SaveConnection(conn types.ModelConnection) (types.ModelConnection, error) {
	return a.connections.Save(conn)
}

// DeleteConnection xoá một kết nối model theo id.
func (a *App) DeleteConnection(id int64) error {
	return a.connections.Delete(id)
}

// SetDefaultConnection đặt kết nối id làm mặc định duy nhất.
func (a *App) SetDefaultConnection(id int64) error {
	return a.connections.SetDefault(id)
}

// TestConnection gọi thử 1 request nhẹ tới Base URL của conn (form data hoặc bản ghi đã lưu),
// trả ok hoặc lỗi kèm thông điệp để FE hiển thị ngay dưới nút "Kiểm tra kết nối".
func (a *App) TestConnection(conn types.ModelConnection) types.ConnectionTestResult {
	return a.connections.TestConnection(conn)
}

// ListRemoteModels gọi GET {base_url}/models của conn (form data hoặc bản ghi đã lưu) và trả
// về danh sách model khả dụng để FE đổ vào bảng editable (S-05).
func (a *App) ListRemoteModels(conn types.ModelConnection) ([]types.RemoteModel, error) {
	return a.connections.ListRemoteModels(conn)
}

// ListConversations trả về toàn bộ phiên hội thoại đã lưu, mới nhất trước.
func (a *App) ListConversations() ([]types.Conversation, error) {
	return a.history.ListConversations()
}

// GetConversation trả về một phiên hội thoại cùng message của nó theo id, phân trang
// theo thời gian gần nhất trước (PG-01): mặc định 20 message gần nhất khi limit <= 0;
// truyền beforeMessageID (id message cũ nhất đã có) để lấy tiếp trang cũ hơn.
func (a *App) GetConversation(id int64, beforeMessageID int64, limit int) (types.ConversationDetail, error) {
	if limit <= 0 {
		limit = 20
	}
	detail, err := a.history.GetConversation(id, beforeMessageID, limit)
	if err != nil {
		return types.ConversationDetail{}, err
	}
	// V2-02: content lưu dạng block (JSON mới, hoặc tương thích đọc cách cũ của V-06) — tách
	// lại ở đây mỗi lần đọc, để mở lại hội thoại cũ vẫn hiện đúng file chip thay vì full nội dung.
	for i, m := range detail.Messages {
		if m.Role != "assistant" {
			continue
		}
		blocks := history.ParseMessageContent(m.Content)
		detail.Messages[i].Content = joinTextBlocks(blocks)
		detail.Messages[i].Blocks = blocks
		if gf := firstFileBlock(blocks); gf != nil {
			detail.Messages[i].GeneratedFile = gf
		}
	}
	return detail, nil
}

// joinTextBlocks nối nội dung các block "text" bằng dòng trống, dùng làm Content hiển thị/
// tương thích ngược cho các phần FE chưa đọc Blocks (V2-02 — FE sẽ đổi ở V2-03).
func joinTextBlocks(blocks []types.MessageBlock) string {
	texts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if b.Type == types.BlockTypeText {
			texts = append(texts, b.Content)
		}
	}
	return strings.Join(texts, "\n\n")
}

// firstFileBlock trả về GeneratedFile của block "file" đầu tiên, nil nếu không có.
func firstFileBlock(blocks []types.MessageBlock) *types.GeneratedFile {
	for _, b := range blocks {
		if b.Type == types.BlockTypeFile {
			return &types.GeneratedFile{Name: b.FileName}
		}
	}
	return nil
}

// SaveMessage thêm một message vào phiên hội thoại conversationId. Nếu conversationId == 0,
// tạo mới một phiên hội thoại (title lấy từ content, cắt ngắn) rồi thêm message vào đó.
// Trả về message đã lưu (bao gồm conversationId thực tế).
func (a *App) SaveMessage(conversationID int64, role, content string) (types.Message, error) {
	if conversationID == 0 {
		title := strings.TrimSpace(content)
		if runes := []rune(title); len(runes) > 80 {
			title = string(runes[:80])
		}
		conv, err := a.history.CreateConversation(title)
		if err != nil {
			return types.Message{}, err
		}
		conversationID = conv.ID
	}
	return a.history.SaveMessage(conversationID, role, content)
}

// defaultContextWindow là tổng token mặc định dùng cho ContextUsage.Total khi chưa có
// metadata context window thật theo từng model (X-01, xem spec phần Giả định — nâng cấp
// khi làn S lưu được kích thước context window theo kết nối/model).
const defaultContextWindow = 8192

// defaultHistoryTokenBudget là ngưỡng token (ước lượng qua llm.EstimateTokens) tối đa
// cho phần lịch sử hội thoại (không tính message system) gửi lên LLM trong SendMessage
// (M-10). Vượt ngưỡng này, các message cũ nhất bị cắt trước, luôn giữ system và câu hỏi
// mới nhất. Hằng số đơn giản — nâng cấp thành cấu hình qua app_settings nếu cần sau này.
const defaultHistoryTokenBudget int64 = 4096

// trimHistoryToTokenBudget cắt bớt các message cũ nhất trong history (không gồm message
// system, đã được chèn riêng trước đó) sao cho tổng ước lượng token không vượt budget,
// luôn giữ nguyên thứ tự và giữ lại message cuối cùng (câu hỏi mới nhất) dù có vượt budget.
func trimHistoryToTokenBudget(history []llm.ChatMessage, budget int64) []llm.ChatMessage {
	var total int64
	for _, m := range history {
		total += llm.EstimateTokens(m.Content)
	}
	start := 0
	for total > budget && start < len(history)-1 {
		total -= llm.EstimateTokens(history[start].Content)
		start++
	}
	return history[start:]
}

// topKChunksForQuestion là số chunk liên quan nhất lấy ra cho mỗi câu hỏi về file lớn (A-05).
const topKChunksForQuestion = 3

// fileMarkerInstruction (V-06, đổi sang JSON block ở V2-02): hướng dẫn AI luôn trả lời theo
// cấu trúc block (thay vì chỉ khi cố ý tạo file) — mọi câu trả lời, kể cả text thường, đều là
// 1 mảng JSON gồm ít nhất 1 phần tử type "text"; chỉ thêm phần tử type "file" khi người dùng
// yêu cầu xuất/tạo file kết quả. Luôn được chèn làm 1 system message riêng, độc lập với
// system_prompt tuỳ chỉnh của người dùng (S-06) — vẫn hoạt động kể cả khi system_prompt rỗng.
const fileMarkerInstruction = `Luôn trả lời TOÀN BỘ bằng đúng 1 mảng JSON duy nhất, không kèm ` +
	`bất kỳ text nào khác ngoài mảng đó, mỗi phần tử có dạng ` +
	`{"type":"text"|"file","content":"...","filename":"ten-file.md" (bắt buộc khi type là ` +
	`"file", luôn kết thúc bằng đuôi .md)}. Câu trả lời bình thường (không yêu cầu xuất file) ` +
	`vẫn phải theo đúng định dạng này, chỉ gồm 1 phần tử type "text" chứa nội dung trả lời. ` +
	`Chỉ thêm phần tử type "file" khi và chỉ khi người dùng yêu cầu xuất/tạo ra một file kết ` +
	`quả (ví dụ "tạo giúp tôi file .md", "xuất báo cáo dạng markdown", "viết ra file tổng hợp"...).`

// SendMessage lưu câu hỏi content của người dùng vào phiên hội thoại conversationID
// (tạo phiên mới nếu conversationID == 0), gọi model của kết nối mặc định (làn S) kèm
// toàn bộ lịch sử hội thoại làm ngữ cảnh, lưu câu trả lời và trả về message assistant
// đã lưu kèm ContextUsage (số token used/total cộng dồn toàn bộ lịch sử, X-01) (M-08).
// Nếu system_prompt (S-06) khác rỗng, chèn làm message role "system" đầu tiên trong
// chatHistory gửi lên LLM (M-09). Phần lịch sử hội thoại (không tính system) bị cắt bớt
// các message cũ nhất nếu tổng ước lượng token vượt defaultHistoryTokenBudget, luôn giữ
// message system và câu hỏi mới nhất (M-10). Nếu chưa có kết nối mặc định hoặc gọi model
// lỗi, trả về error — câu hỏi của người dùng vẫn được giữ lại trong lịch sử.
//
// Nếu fileID != 0, câu hỏi dùng nội dung file đó làm ngữ cảnh (A-05): file nhỏ
// (analysis.IsSmallFile) đưa thẳng toàn bộ nội dung vào ngữ cảnh (A-01); file lớn chỉ
// chunk+embed một lần (bỏ qua nếu đã có, embedding.HasChunks) rồi lấy top-k chunk gần câu
// hỏi nhất (A-02–A-04). Nội dung file luôn được bọc delimiter chống prompt injection
// (analysis.BuildReferenceBlock, A-07). Trong lúc xử lý, phát event ChatProcessingStep
// theo từng mốc thật ("Đọc nội dung file" → ["Tìm đoạn liên quan" nếu file lớn] →
// "Soạn câu trả lời") để FE hiển thị khối "các bước xử lý" đúng thực tế; khi fileID == 0
// (chat tự do, R-03) vẫn phát tối thiểu bước "Soạn câu trả lời" (doing → done) trong lúc
// chờ LLM.
//
// Gọi model qua llm.ChatStream (R-04): mỗi đoạn nội dung nhận được trong lúc model đang
// sinh phát event ChatStreamChunk (FE hiển thị dần); ngay trước khi trả về thành công,
// phát đúng 1 event ChatStreamDone kèm ChatReply cuối cùng. Signature IPC không đổi —
// vẫn trả về ChatReply đầy đủ khi SendMessage hoàn tất, các event trên chỉ là kênh phụ.
func (a *App) SendMessage(conversationID int64, content string, fileID int64) (types.ChatReply, error) {
	userMsg, err := a.SaveMessage(conversationID, "user", content)
	if err != nil {
		return types.ChatReply{}, err
	}

	conn, err := a.connections.GetDefault()
	if err != nil {
		return types.ChatReply{}, err
	}

	var fileContextMsgs []llm.ChatMessage
	if fileID != 0 {
		fileContextMsgs, err = a.buildFileContextMessages(conn, fileID, content)
		if err != nil {
			return types.ChatReply{}, err
		}
	}

	var urlContextMsgs []llm.ChatMessage
	var crawledPage *types.CrawledPage
	if url, ok := webcrawl.ExtractURL(content); ok {
		urlContextMsgs, crawledPage, err = a.buildURLContextMessages(url)
		if err != nil {
			return types.ChatReply{}, err
		}
	}

	// PG-01: limit=0 ở tầng repository nghĩa là không giới hạn — giữ nguyên toàn bộ lịch sử
	// làm ngữ cảnh gửi model, không bị cắt theo trang 20 tin (đó chỉ áp dụng ở IPC công khai).
	detail, err := a.history.GetConversation(userMsg.ConversationID, 0, 0)
	if err != nil {
		return types.ChatReply{}, err
	}
	systemPrompt, err := a.settings.Get("system_prompt")
	if err != nil {
		return types.ChatReply{}, err
	}
	// V-06: gộp chung 1 system message duy nhất (system_prompt tuỳ chỉnh, nếu có, + hướng dẫn
	// chỉ báo file kết quả) — một số model/template chat (vd. Gemma qua LM Studio) chỉ đọc đúng
	// 1 message role "system", bỏ qua hoặc gộp sai khi có từ 2 system message trở lên.
	systemContent := fileMarkerInstruction
	if systemPrompt != "" {
		systemContent = systemPrompt + "\n\n" + fileMarkerInstruction
	}
	systemMsg := llm.ChatMessage{Role: "system", Content: systemContent}
	convHistory := make([]llm.ChatMessage, 0, len(detail.Messages))
	for _, m := range detail.Messages {
		convHistory = append(convHistory, llm.ChatMessage{Role: m.Role, Content: m.Content})
	}
	convHistory = trimHistoryToTokenBudget(convHistory, defaultHistoryTokenBudget)

	chatHistory := make([]llm.ChatMessage, 0, len(convHistory)+len(fileContextMsgs)+2)
	chatHistory = append(chatHistory, systemMsg)
	chatHistory = append(chatHistory, fileContextMsgs...)
	chatHistory = append(chatHistory, urlContextMsgs...)
	chatHistory = append(chatHistory, convHistory...)

	// R-03: luôn phát bước "Soạn câu trả lời" dù chat tự do (fileID == 0), để FE hiện
	// khối "đang xử lý" tối thiểu 1 bước trong lúc chờ LLM, không chỉ khi có file ngữ cảnh.
	a.emitProcessingStep("Soạn câu trả lời", types.ProcessingStepDoing)
	result, err := llm.ChatStream(conn, chatHistory, func(delta string) {
		a.emitChatStreamChunk(userMsg.ConversationID, delta)
	})
	if err != nil {
		return types.ChatReply{}, fmt.Errorf("gọi model thất bại: %w", err)
	}
	a.emitProcessingStep("Soạn câu trả lời", types.ProcessingStepDone)

	// V2-02: đọc câu trả lời của AI theo block (ParseMessageContent đọc được cả JSON mảng
	// block mới lẫn chỉ báo marker cũ của V-06, fallback 1 block text nếu không khớp gì —
	// FR-002/FR-003) — LƯU LẠI theo đúng cấu trúc mới (SerializeMessageContent) để mở lại hội
	// thoại sau không cần đoán qua chỉ báo text nữa (FR-005).
	blocks := history.ParseMessageContent(result.Content)
	clean := joinTextBlocks(blocks)

	assistantMsg, err := a.history.SaveMessage(userMsg.ConversationID, "assistant", history.SerializeMessageContent(blocks))
	if err != nil {
		return types.ChatReply{}, err
	}
	assistantMsg.Content = clean
	assistantMsg.Blocks = blocks

	used := result.UsageTokens
	if used == 0 {
		for _, m := range chatHistory {
			used += llm.EstimateTokens(m.Content)
		}
		used += llm.EstimateTokens(clean)
	}

	reply := types.ChatReply{
		Message:       assistantMsg,
		ContextUsage:  types.ContextUsage{Used: used, Total: defaultContextWindow},
		CrawledPage:   crawledPage,
		GeneratedFile: firstFileBlock(blocks),
		Blocks:        blocks,
	}
	a.notifyIfHidden(userMsg.ConversationID, clean)
	a.emitChatStreamDone(userMsg.ConversationID, reply)
	return reply, nil
}

// emitChatStreamChunk phát event ChatStreamChunk (R-04) — không làm gì nếu chưa có ctx.
func (a *App) emitChatStreamChunk(conversationID int64, delta string) {
	if a.app == nil {
		return
	}
	a.app.Event.Emit(events.ChatStreamChunk, types.ChatStreamChunkEvent{ConversationID: conversationID, Delta: delta})
}

// emitChatStreamDone phát event ChatStreamDone (R-04) ngay trước khi SendMessage trả về
// thành công — không làm gì nếu chưa có ctx.
func (a *App) emitChatStreamDone(conversationID int64, reply types.ChatReply) {
	if a.app == nil {
		return
	}
	a.app.Event.Emit(events.ChatStreamDone, types.ChatStreamDoneEvent{ConversationID: conversationID, Reply: reply})
}

// emitProcessingStep phát event ChatProcessingStep (A-05) — không làm gì nếu chưa có ctx
// (ví dụ trong test không chạy qua Wails runtime thật).
func (a *App) emitProcessingStep(step string, status types.ProcessingStepStatus) {
	if a.app == nil {
		return
	}
	a.app.Event.Emit(events.ChatProcessingStep, types.ProcessingStepEvent{Step: step, Status: status})
}

// buildFileContextMessages dựng các message ngữ cảnh (role "user") từ nội dung file fileID
// để chèn trước câu hỏi hiện tại trong chatHistory (A-05). File nhỏ: toàn bộ nội dung bọc
// qua BuildReferenceBlock (A-01 + A-07). File lớn: chunk+embed một lần nếu chưa có
// (embedding.HasChunks, A-02/A-03), lấy top-k chunk gần câu hỏi nhất theo embedding câu hỏi
// (A-04), mỗi chunk một message ngữ cảnh riêng. Phát ChatProcessingStep "Đọc nội dung file"
// và (nếu file lớn) "Tìm đoạn liên quan".
func (a *App) buildFileContextMessages(conn types.ModelConnection, fileID int64, question string) ([]llm.ChatMessage, error) {
	rec, err := a.files.GetByID(fileID)
	if err != nil {
		return nil, err
	}

	a.emitProcessingStep("Đọc nội dung file", types.ProcessingStepDoing)
	mdContent, err := a.GetOrConvert(fileID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(mdContent) == "" {
		return nil, fmt.Errorf("file %q chưa có nội dung để làm ngữ cảnh", rec.Name)
	}
	a.emitProcessingStep("Đọc nội dung file", types.ProcessingStepDone)

	if analysis.IsSmallFile(mdContent, 0) {
		return []llm.ChatMessage{
			{Role: "user", Content: analysis.BuildReferenceBlock(rec.Name, "", mdContent)},
		}, nil
	}

	a.emitProcessingStep("Tìm đoạn liên quan", types.ProcessingStepDoing)

	hasChunks, err := a.embedding.HasChunks(fileID)
	if err != nil {
		return nil, err
	}
	if !hasChunks {
		chunks := analysis.ChunkMarkdown(mdContent, analysis.DefaultSmallFileTokenThreshold*4)
		headings := make([]string, len(chunks))
		contents := make([]string, len(chunks))
		for i, c := range chunks {
			headings[i] = c.Heading
			contents[i] = c.Content
		}
		chunkIDs, err := a.embedding.SaveChunks(fileID, headings, contents)
		if err != nil {
			return nil, err
		}
		if err := a.embedding.GenerateAndSave(conn, conn.DefaultModelID, chunkIDs, contents); err != nil {
			return nil, err
		}
	}

	queryVectors, err := a.embedding.FetchEmbeddings(conn, conn.DefaultModelID, []string{question})
	if err != nil {
		return nil, err
	}
	topChunks, err := a.embedding.TopKChunks(fileID, queryVectors[0], topKChunksForQuestion)
	if err != nil {
		return nil, err
	}

	a.emitProcessingStep("Tìm đoạn liên quan", types.ProcessingStepDone)

	msgs := make([]llm.ChatMessage, 0, len(topChunks))
	for _, c := range topChunks {
		msgs = append(msgs, llm.ChatMessage{
			Role:    "user",
			Content: analysis.BuildReferenceBlock(rec.Name, c.Heading, c.Content),
		})
	}
	return msgs, nil
}

// CheckForUpdate gọi app.Updater.Check (U-04/U-05) và trả kết quả cho FE
// (U-06). Khi có bản mới hơn, phát thêm event UpdateAvailable để Core có thể
// chủ động báo (ngoài lần gọi tường minh này).
func (a *App) CheckForUpdate() (types.UpdateCheckResult, error) {
	if a.app == nil || a.app.Updater == nil {
		return types.UpdateCheckResult{}, fmt.Errorf("updater chưa sẵn sàng")
	}

	rel, err := a.app.Updater.Check(context.Background())
	result, shouldEmit, err := mapUpdateCheck(rel, err)
	if err != nil {
		return types.UpdateCheckResult{}, err
	}
	if shouldEmit {
		a.app.Event.Emit(events.UpdateAvailable, result)
	}
	return result, nil
}

// GetSetting trả về giá trị của một cài đặt theo key (vd "system_prompt", "user_prompt_default").
// Trả về chuỗi rỗng nếu key chưa tồn tại.
func (a *App) GetSetting(key string) (string, error) {
	return a.settings.Get(key)
}

// SaveSetting tạo mới hoặc ghi đè giá trị của một cài đặt theo key.
func (a *App) SaveSetting(key, value string) error {
	return a.settings.Save(key, value)
}

// UploadFile nhận đường dẫn file, lưu metadata vào bảng files, chọn parser theo đuôi
// file và emit event tiến trình (file:parsing-started, file:parsing-done) (F-05).
func (a *App) UploadFile(path string) (types.FileRecord, error) {
	fileType, err := files.SelectParserType(path)
	if err != nil {
		return types.FileRecord{}, err
	}

	storageDir, err := appStorageDir()
	if err != nil {
		return types.FileRecord{}, err
	}

	rec, err := a.files.Create(path, filepath.Base(path), fileType, storageDir)
	if err != nil {
		return types.FileRecord{}, err
	}

	a.app.Event.Emit(events.FileParsingStarted, rec)

	var parseErr error
	switch fileType {
	case "excel":
		_, parseErr = parser.ParseExcel(rec.Path)
	case "docx":
		_, parseErr = parser.ParseDocx(rec.Path)
	case "pdf":
		_, parseErr = parser.ParsePDF(rec.Path)
	}

	if parseErr != nil {
		a.app.Event.Emit(events.FileParsingDone, map[string]any{
			"file":  rec,
			"error": parseErr.Error(),
		})
		return types.FileRecord{}, fmt.Errorf("đọc nội dung file %q: %w", path, parseErr)
	}

	a.app.Event.Emit(events.FileParsingDone, map[string]any{
		"file": rec,
	})
	return rec, nil
}

// SelectFiles mở hộp thoại chọn file native của hệ điều hành (R-14 — thay
// input HTML type=file để tránh app tự đóng khi hủy hộp thoại trên một số
// bản WebKitGTK). Trả về danh sách đường dẫn đã chọn, mảng rỗng nếu người
// dùng hủy/đóng hộp thoại (không phải lỗi).
func (a *App) SelectFiles() ([]string, error) {
	paths, err := a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                   "Chọn file đính kèm",
		CanChooseFiles:          true,
		AllowsMultipleSelection: true,
	}).PromptForMultipleSelection()
	if err != nil {
		return nil, fmt.Errorf("mở hộp thoại chọn file: %w", err)
	}
	if paths == nil {
		return []string{}, nil
	}
	return paths, nil
}

// GetOrConvert trả về nội dung Markdown của file fileId, lấy từ cache
// (bảng file_conversions) nếu đã convert trước đó, convert mới và ghi cache
// nếu chưa (D-04).
func (a *App) GetOrConvert(fileID int64) (string, error) {
	rec, err := a.files.GetByID(fileID)
	if err != nil {
		return "", err
	}
	return a.files.GetOrConvert(fileID, func() (string, error) {
		return convertFileToMarkdown(rec.Path, rec.FileType)
	})
}

// convertFileToMarkdown parse file theo path/fileType rồi chuyển sang Markdown.
func convertFileToMarkdown(path, fileType string) (string, error) {
	switch fileType {
	case "excel":
		sheets, err := parser.ParseExcel(path)
		if err != nil {
			return "", fmt.Errorf("đọc nội dung file %q: %w", path, err)
		}
		return converter.SheetsToMarkdown(sheets), nil
	case "docx":
		blocks, err := parser.ParseDocx(path)
		if err != nil {
			return "", fmt.Errorf("đọc nội dung file %q: %w", path, err)
		}
		return converter.ConvertDocxToMarkdown(blocks), nil
	case "pdf":
		pages, err := parser.ParsePDF(path)
		if err != nil {
			return "", fmt.Errorf("đọc nội dung file %q: %w", path, err)
		}
		return converter.PDFToMarkdown(pages), nil
	default:
		return "", fmt.Errorf("định dạng file không được hỗ trợ: %q", fileType)
	}
}

// ExportMarkdownFile (D-05) mở hộp thoại lưu file của hệ điều hành và ghi nội dung
// markdown (lấy lại qua GetOrConvert, có cache D-04) của fileID ra đường dẫn người
// dùng chọn. Người dùng huỷ hộp thoại → trả về nil, không coi là lỗi.
func (a *App) ExportMarkdownFile(fileID int64, defaultName string) error {
	content, err := a.GetOrConvert(fileID)
	if err != nil {
		return err
	}

	path, err := a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Filename: defaultName,
	}).PromptForSingleSelection()
	if err != nil {
		return fmt.Errorf("mở hộp thoại lưu file: %w", err)
	}
	if path == "" {
		return nil
	}

	return writeMarkdownToPath(path, content)
}

// ExportMarkdownContent (V-04) mở hộp thoại lưu file của hệ điều hành và ghi thẳng content
// (nội dung markdown đã hiển thị trong chat, không gắn với file nào trong DB — ví dụ do LLM
// tự sinh theo yêu cầu chat) ra đường dẫn người dùng chọn. Khác ExportMarkdownFile (D-05): không
// có fileID nên không gọi GetOrConvert. Người dùng huỷ hộp thoại → trả về nil, không coi là lỗi.
func (a *App) ExportMarkdownContent(content, defaultName string) error {
	path, err := a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Filename: defaultName,
	}).PromptForSingleSelection()
	if err != nil {
		return fmt.Errorf("mở hộp thoại lưu file: %w", err)
	}
	if path == "" {
		return nil
	}

	return writeMarkdownToPath(path, content)
}

// writeMarkdownToPath ghi content ra path, tách riêng khỏi ExportMarkdownFile để
// unit test được mà không cần Dialog.SaveFileWithOptions (cần GUI thật).
func writeMarkdownToPath(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("ghi file %q: %w", path, err)
	}
	return nil
}

// appDBPath trả về đường dẫn file SQLite trong thư mục config của người dùng
// (ví dụ ~/.config/sora-agent-studio/app.db trên Linux).
func appDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("xác định thư mục config: %w", err)
	}

	appDir := filepath.Join(dir, "sora-agent-studio")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", fmt.Errorf("tạo thư mục %q: %w", appDir, err)
	}

	return filepath.Join(appDir, "app.db"), nil
}

// appMasterKeyPath trả về đường dẫn file master key dùng mã hoá api_key tại rest
// (S-08), tách biệt khỏi file SQLite, cùng thư mục config của người dùng (ví dụ
// ~/.config/sora-agent-studio/master.key trên Linux).
func appMasterKeyPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("xác định thư mục config: %w", err)
	}

	appDir := filepath.Join(dir, "sora-agent-studio")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", fmt.Errorf("tạo thư mục %q: %w", appDir, err)
	}

	return filepath.Join(appDir, "master.key"), nil
}

// appStorageDir trả về thư mục user data dùng để lưu bản sao file đã upload
// (cùng cấp với thư mục chứa app.db), ví dụ ~/.config/sora-agent-studio trên
// Linux — files.Repository.Create tạo thêm thư mục con files/YYYY/MM/ bên
// trong (F-07).
func appStorageDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("xác định thư mục config: %w", err)
	}

	appDir := filepath.Join(dir, "sora-agent-studio")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", fmt.Errorf("tạo thư mục %q: %w", appDir, err)
	}

	return appDir, nil
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
