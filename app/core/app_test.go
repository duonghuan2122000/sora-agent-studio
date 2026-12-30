package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"sora-agent-studio/core/internal/connections"
	"sora-agent-studio/core/internal/crypto"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/internal/embedding"
	"sora-agent-studio/core/internal/files"
	"sora-agent-studio/core/internal/history"
	"sora-agent-studio/core/internal/llm"
	"sora-agent-studio/core/internal/settings"
	"sora-agent-studio/core/internal/webcrawl"
	"sora-agent-studio/core/pkg/types"
)

// sseChat dựng response Server-Sent Events chuẩn OpenAI-compatible (stream: true) với
// toàn bộ content trong 1 chunk duy nhất, dùng cho mock server trong test SendMessage
// (R-04: SendMessage nay gọi llm.ChatStream thay vì llm.Chat).
func sseChat(content string) string {
	chunk, _ := json.Marshal(map[string]any{
		"choices": []map[string]any{{"delta": map[string]any{"content": content}}},
	})
	return "data: " + string(chunk) + "\n\ndata: [DONE]\n\n"
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}

	key, err := crypto.LoadOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
	if err != nil {
		t.Fatalf("tạo master key test: %v", err)
	}
	cipher, err := crypto.NewCipher(key)
	if err != nil {
		t.Fatalf("tạo cipher test: %v", err)
	}

	return &App{
		db:          db,
		connections: connections.New(db, cipher),
		history:     history.New(db),
		settings:    settings.New(db),
		files:       files.New(db),
		embedding:   embedding.New(db),
		webcrawl:    webcrawl.New(db),
	}
}

// withCrawlURL swap crawlURL trong lúc test (K-05), tránh mock mạng/SSRF thật.
func withCrawlURL(t *testing.T, fn func(rawURL string) (string, string, error)) {
	t.Helper()
	orig := crawlURL
	t.Cleanup(func() { crawlURL = orig })
	crawlURL = fn
}

func TestSendMessageSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("chào bạn")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "xin chào", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	msg := reply.Message
	if msg.Role != "assistant" || msg.Content != "chào bạn" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if reply.ContextUsage.Used <= 0 || reply.ContextUsage.Total <= 0 {
		t.Fatalf("expected ContextUsage dương, got %+v", reply.ContextUsage)
	}

	detail, err := a.history.GetConversation(msg.ConversationID, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 2 || detail.Messages[0].Role != "user" || detail.Messages[0].Content != "xin chào" {
		t.Fatalf("unexpected messages đã lưu: %+v", detail.Messages)
	}
}

// TestSendMessageNotifiesOnlyWhenWindowHidden (T-04): SendMessage hoàn tất lúc cửa sổ ẩn →
// replyNotifier được gọi đúng 1 lần kèm đúng conversationID + preview; lúc cửa sổ hiện (mặc
// định, hoặc sau khi SetWindowHidden(false)) → không gọi.
func TestSendMessageNotifiesOnlyWhenWindowHidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat(strings.Repeat("a", 150))))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	var gotConvID int64
	var gotPreview string
	calls := 0
	a.SetReplyNotifier(func(conversationID int64, preview string) {
		calls++
		gotConvID = conversationID
		gotPreview = preview
	})

	reply, err := a.SendMessage(0, "mặc định đang hiện", 0)
	if err != nil {
		t.Fatalf("send message (hiện): %v", err)
	}
	if calls != 0 {
		t.Fatalf("không được gọi notifier khi cửa sổ đang hiện, calls=%d", calls)
	}

	a.SetWindowHidden(true)
	reply, err = a.SendMessage(reply.Message.ConversationID, "khi ẩn", 0)
	if err != nil {
		t.Fatalf("send message (ẩn): %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected notifier gọi đúng 1 lần, calls=%d", calls)
	}
	if gotConvID != reply.Message.ConversationID {
		t.Fatalf("conversationID sai: got %d want %d", gotConvID, reply.Message.ConversationID)
	}
	if len([]rune(gotPreview)) != 123 || !strings.HasSuffix(gotPreview, "...") {
		t.Fatalf("preview chưa cắt ngắn đúng: %q", gotPreview)
	}

	a.SetWindowHidden(false)
	if _, err := a.SendMessage(reply.Message.ConversationID, "lại hiện", 0); err != nil {
		t.Fatalf("send message (lại hiện): %v", err)
	}
	if calls != 1 {
		t.Fatalf("không được gọi thêm khi cửa sổ hiện lại, calls=%d", calls)
	}
}

// TestSendMessageNotifierTatTuyChon (T-07): tắt notifications_enabled + cửa sổ ẩn → notifier
// không được gọi; mặc định (chưa cấu hình) + cửa sổ ẩn → vẫn gọi bình thường.
func TestSendMessageNotifierTatTuyChon(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("ok")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	calls := 0
	a.SetReplyNotifier(func(conversationID int64, preview string) { calls++ })
	a.SetWindowHidden(true)

	// FR-003: chưa cấu hình gì (mặc định) → vẫn gửi.
	reply, err := a.SendMessage(0, "câu hỏi 1", 0)
	if err != nil {
		t.Fatalf("send message (mặc định): %v", err)
	}
	if calls != 1 {
		t.Fatalf("mặc định chưa cấu hình phải bật, calls=%d", calls)
	}

	// FR-002: tắt tuỳ chọn → không gửi nữa.
	if err := a.settings.Save("notifications_enabled", "false"); err != nil {
		t.Fatalf("save setting: %v", err)
	}
	if _, err := a.SendMessage(reply.Message.ConversationID, "câu hỏi 2", 0); err != nil {
		t.Fatalf("send message (tắt): %v", err)
	}
	if calls != 1 {
		t.Fatalf("không được gọi notifier khi đã tắt tuỳ chọn, calls=%d", calls)
	}

	// Bật lại → gửi bình thường.
	if err := a.settings.Save("notifications_enabled", "true"); err != nil {
		t.Fatalf("save setting: %v", err)
	}
	if _, err := a.SendMessage(reply.Message.ConversationID, "câu hỏi 3", 0); err != nil {
		t.Fatalf("send message (bật lại): %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected gọi lại sau khi bật, calls=%d", calls)
	}
}

// TestExtractCrawledMarkdown_SpaRong_BaoLoiRoRang (K-08): HTML thô kiểu SPA (chỉ có khung div
// rỗng, nội dung thật render bằng JS phía client) phải báo lỗi rõ ràng, không coi là thành công
// với nội dung gần rỗng.
func TestExtractCrawledMarkdown_SpaRong_BaoLoiRoRang(t *testing.T) {
	spaHTML := []byte(`<html><head><title>App</title></head><body><div id="root"></div></body></html>`)
	title, md, err := extractCrawledMarkdown(spaHTML)
	if err == nil {
		t.Fatalf("expected lỗi cho HTML dạng SPA rỗng, got title=%q md=%q", title, md)
	}
}

// TestExtractCrawledMarkdown_BaiVietBinhThuong_VanThanhCong (K-08): bài viết có nội dung tĩnh đủ
// dài vẫn crawl thành công như trước, không bị ngưỡng mới ảnh hưởng.
func TestExtractCrawledMarkdown_BaiVietBinhThuong_VanThanhCong(t *testing.T) {
	longParagraph := strings.Repeat("Đây là một đoạn văn bản dài đủ để vượt qua ngưỡng tối thiểu. ", 5)
	html := `<html><head><title>Bài viết</title></head><body><article><p>` + longParagraph + `</p></article></body></html>`
	title, md, err := extractCrawledMarkdown([]byte(html))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Bài viết" || md == "" {
		t.Fatalf("got title=%q md=%q", title, md)
	}
}

// TestPreviewTextCatNganTheoRune (T-04): preview không vỡ ký tự UTF-8 đa byte.
func TestPreviewTextCatNganTheoRune(t *testing.T) {
	if got := previewText("ngắn", 120); got != "ngắn" {
		t.Fatalf("không nên cắt chuỗi ngắn, got %q", got)
	}
	long := strings.Repeat("đ", 200)
	got := previewText(long, 120)
	if len([]rune(got)) != 123 || !strings.HasSuffix(got, "...") {
		t.Fatalf("cắt sai: len=%d got=%q", len([]rune(got)), got)
	}
}

// seedTestFile tạo 1 bản ghi files + file_conversions sẵn (nội dung .md đã cache), trả về fileID.
// Tránh phải convert file thật từ disk trong test (A-05).
func seedTestFile(t *testing.T, a *App, name, mdContent string) int64 {
	t.Helper()
	res, err := a.db.Exec(`INSERT INTO files (path, name, file_type) VALUES (?, ?, ?)`, "/tmp/"+name, name, "docx")
	if err != nil {
		t.Fatalf("insert file test: %v", err)
	}
	fileID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("lastInsertId: %v", err)
	}
	if _, err := a.db.Exec(`INSERT INTO file_conversions (file_id, md_content) VALUES (?, ?)`, fileID, mdContent); err != nil {
		t.Fatalf("seed file_conversions: %v", err)
	}
	return fileID
}

func TestSendMessageWithoutFileKeepsPlainChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("chào bạn")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "xin chào", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.Message.Content != "chào bạn" {
		t.Fatalf("unexpected message: %+v", reply.Message)
	}
}

func TestSendMessageWithSmallFileUsesDirectContext(t *testing.T) {
	var lastChatBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lastChatBody = string(body)
		_, _ = w.Write([]byte(sseChat("trả lời theo file")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	fileID := seedTestFile(t, a, "bao-cao.docx", "Doanh thu quý 4 đạt 4.82 tỷ đồng.")

	reply, err := a.SendMessage(0, "doanh thu quý 4 là bao nhiêu?", fileID)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.Message.Content != "trả lời theo file" {
		t.Fatalf("unexpected message: %+v", reply.Message)
	}
	if !strings.Contains(lastChatBody, "4.82 tỷ đồng") || !strings.Contains(lastChatBody, "bao-cao.docx") {
		t.Fatalf("request gửi LLM không chứa nội dung file/tên file: %s", lastChatBody)
	}
}

func TestSendMessageWithLargeFileUsesTopKChunksAndReusesEmbeddings(t *testing.T) {
	embeddingCalls := 0
	var lastChatBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/embeddings":
			embeddingCalls++
			var req struct {
				Input []string `json:"input"`
			}
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &req)
			data := make([]map[string]any, len(req.Input))
			for i, text := range req.Input {
				// vector giả lập: ưu tiên text chứa "doanh thu" gần câu hỏi hơn.
				v := 0.1
				if strings.Contains(text, "doanh thu") {
					v = 0.9
				}
				data[i] = map[string]any{"index": i, "embedding": []float64{v, 1 - v}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		case "/chat/completions":
			body, _ := io.ReadAll(r.Body)
			lastChatBody = string(body)
			_, _ = w.Write([]byte(sseChat("trả lời theo đoạn liên quan")))
		}
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	filler := strings.Repeat("Đoạn nội dung không liên quan đến câu hỏi, chỉ để tăng độ dài file. ", 100)
	bigContent := "# Doanh thu\nDoanh thu quý 4 đạt 4.82 tỷ đồng.\n\n" +
		"# Mục A\n" + filler + "\n\n# Mục B\n" + filler + "\n\n# Mục C\n" + filler + "\n\n# Mục D\n" + filler
	fileID := seedTestFile(t, a, "bao-cao-dai.docx", bigContent)

	reply, err := a.SendMessage(0, "doanh thu quý 4 là bao nhiêu?", fileID)
	if err != nil {
		t.Fatalf("send message 1: %v", err)
	}
	if reply.Message.Content != "trả lời theo đoạn liên quan" {
		t.Fatalf("unexpected message: %+v", reply.Message)
	}
	if !strings.Contains(lastChatBody, "4.82 tỷ đồng") {
		t.Fatalf("request gửi LLM không chứa đoạn liên quan nhất: %s", lastChatBody)
	}
	if strings.Contains(lastChatBody, "Mục C") || strings.Contains(lastChatBody, "Mục D") {
		t.Fatalf("request gửi LLM không nên chứa toàn bộ các mục không liên quan của file lớn: %s", lastChatBody)
	}
	callsAfterFirst := embeddingCalls

	if _, err := a.SendMessage(0, "công ty có bao nhiêu nhân viên?", fileID); err != nil {
		t.Fatalf("send message 2: %v", err)
	}
	// Lượt 2 chỉ gọi embedding cho câu hỏi mới (1 lần), không chunk+embed lại toàn file (FR-007).
	if embeddingCalls != callsAfterFirst+1 {
		t.Fatalf("expected chỉ +1 lần gọi embedding ở lượt 2 (không re-embed toàn file), callsAfterFirst=%d, total=%d", callsAfterFirst, embeddingCalls)
	}
}

func TestSendMessageContextUsageAccumulates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("câu trả lời dài hơn chút để tăng token")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	first, err := a.SendMessage(0, "câu hỏi đầu tiên", 0)
	if err != nil {
		t.Fatalf("send message 1: %v", err)
	}

	second, err := a.SendMessage(first.Message.ConversationID, "câu hỏi thứ hai", 0)
	if err != nil {
		t.Fatalf("send message 2: %v", err)
	}

	if second.ContextUsage.Used <= first.ContextUsage.Used {
		t.Fatalf("expected used cộng dồn tăng: lượt 1=%d, lượt 2=%d", first.ContextUsage.Used, second.ContextUsage.Used)
	}
}

func TestSendMessageInsertsSystemPrompt(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(sseChat("chào bạn")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", "Bạn là trợ lý hữu ích."); err != nil {
		t.Fatalf("save system_prompt: %v", err)
	}

	if _, err := a.SendMessage(0, "xin chào", 0); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	if len(messages) == 0 {
		t.Fatalf("expected messages gửi tới llm.Chat, got %+v", gotBody)
	}
	// V-06: gộp vào đúng 1 system message duy nhất (system_prompt + fileMarkerInstruction) —
	// một số model/template (Gemma...) chỉ đọc đúng 1 system message.
	want := "Bạn là trợ lý hữu ích.\n\n" + fileMarkerInstruction
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" || first["content"] != want {
		t.Fatalf("expected message đầu tiên là system_prompt + fileMarkerInstruction gộp, got %+v", first)
	}
	for _, m := range messages[1:] {
		mm, _ := m.(map[string]any)
		if mm["role"] == "system" {
			t.Fatalf("không được có message system thứ hai, got %+v", messages)
		}
	}
}

// TestSendMessageEmptySystemPromptStillInsertsFileMarkerInstruction (V-06): system_prompt
// (S-06) rỗng không có nghĩa là KHÔNG có message system nào — chỉ báo file kết quả
// (fileMarkerInstruction) vẫn luôn được chèn, độc lập với system_prompt tuỳ chỉnh.
func TestSendMessageEmptySystemPromptStillInsertsFileMarkerInstruction(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(sseChat("chào bạn")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", ""); err != nil {
		t.Fatalf("save system_prompt rỗng: %v", err)
	}

	if _, err := a.SendMessage(0, "xin chào", 0); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	if len(messages) == 0 {
		t.Fatalf("expected messages gửi tới llm.Chat, got %+v", gotBody)
	}
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" || first["content"] != fileMarkerInstruction {
		t.Fatalf("expected message đầu tiên là fileMarkerInstruction (vì system_prompt rỗng), got %+v", first)
	}
	for _, m := range messages[1:] {
		mm, _ := m.(map[string]any)
		if mm["role"] == "system" {
			t.Fatalf("không được có message system thứ hai khi system_prompt rỗng, got %+v", messages)
		}
	}
}

func TestSendMessageTrimsHistoryOverTokenBudget(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(sseChat("chào bạn")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", "Bạn là trợ lý hữu ích."); err != nil {
		t.Fatalf("save system_prompt: %v", err)
	}

	// Tạo conversation với lịch sử cũ vượt xa defaultHistoryTokenBudget (mỗi message ~2000
	// ký tự ~ 500 token ước lượng, nhiều message cộng dồn vượt ngưỡng 4096).
	oldContent := make([]byte, 2000)
	for i := range oldContent {
		oldContent[i] = 'a'
	}
	conv, err := a.history.CreateConversation("hội thoại dài")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := a.history.SaveMessage(conv.ID, "user", string(oldContent)); err != nil {
			t.Fatalf("save old message %d: %v", i, err)
		}
	}

	if _, err := a.SendMessage(conv.ID, "câu hỏi mới nhất", 0); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	if len(messages) == 0 {
		t.Fatalf("expected messages gửi tới llm.Chat, got %+v", gotBody)
	}
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" {
		t.Fatalf("expected message đầu tiên là system, got %+v", first)
	}
	last, _ := messages[len(messages)-1].(map[string]any)
	if last["content"] != "câu hỏi mới nhất" {
		t.Fatalf("expected message cuối cùng là câu hỏi mới nhất, got %+v", last)
	}
	// 10 message cũ (2000 ký tự ~ 500 token) + system + câu hỏi mới phải bị cắt bớt phần
	// cũ: tổng số message gửi đi phải ít hơn 10 message cũ + system + câu hỏi mới (12).
	if len(messages) >= 12 {
		t.Fatalf("expected lịch sử cũ bị cắt bớt, got %d messages", len(messages))
	}
}

func TestTrimHistoryToTokenBudgetKeepsLatestAndOrder(t *testing.T) {
	history := []llm.ChatMessage{
		{Role: "user", Content: "aaaaaaaaaa"},      // ~2 token
		{Role: "assistant", Content: "bbbbbbbbbb"}, // ~2 token
		{Role: "user", Content: "cccccccccc"},      // ~2 token
	}
	trimmed := trimHistoryToTokenBudget(history, 3)
	if len(trimmed) == 0 || trimmed[len(trimmed)-1].Content != "cccccccccc" {
		t.Fatalf("expected message cuối cùng luôn còn lại, got %+v", trimmed)
	}
	if len(trimmed) >= len(history) {
		t.Fatalf("expected history bị cắt bớt khi vượt budget, got %d messages", len(trimmed))
	}
}

func TestSendMessageNoDefaultConnection(t *testing.T) {
	a := newTestApp(t)

	_, err := a.SendMessage(0, "xin chào", 0)
	if err != connections.ErrNoDefault {
		t.Fatalf("expected ErrNoDefault, got %v", err)
	}

	list, err := a.history.ListConversations()
	if err != nil {
		t.Fatalf("list conversations: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("câu hỏi của người dùng phải vẫn được lưu lại, got %d conversation", len(list))
	}
}

func TestSendMessageModelError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	_, err := a.SendMessage(0, "xin chào", 0)
	if err == nil {
		t.Fatal("expected error khi model trả lỗi")
	}

	detail, err := a.history.GetConversation(1, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 1 || detail.Messages[0].Role != "user" {
		t.Fatalf("message lỗi không được lưu, chỉ còn message user: %+v", detail.Messages)
	}
}

func TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao(t *testing.T) {
	var lastChatBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lastChatBody = string(body)
		_, _ = w.Write([]byte(sseChat("trả lời theo trang web")))
	}))
	defer srv.Close()

	withCrawlURL(t, func(rawURL string) (string, string, error) {
		return "Tiêu đề trang", "Nội dung chính của trang.", nil
	})

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "nội dung https://example.com/bai-viet nói gì?", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.CrawledPage == nil || reply.CrawledPage.URL != "https://example.com/bai-viet" ||
		reply.CrawledPage.Title != "Tiêu đề trang" || reply.CrawledPage.Content != "Nội dung chính của trang." {
		t.Fatalf("expected CrawledPage đúng (K-06), got: %+v", reply.CrawledPage)
	}
	if reply.Message.Content != "trả lời theo trang web" {
		t.Fatalf("unexpected message: %+v", reply.Message)
	}
	if !strings.Contains(lastChatBody, "Nội dung chính của trang.") {
		t.Fatalf("expected nội dung trang trong request tới model, got: %s", lastChatBody)
	}
	if !strings.Contains(lastChatBody, "DỮ LIỆU THAM KHẢO") {
		t.Fatalf("expected nội dung trang được bọc khối tham khảo, got: %s", lastChatBody)
	}
}

func TestSendMessageWithURL_CrawlLoi_TraLoiRoRang(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("không được gọi model khi crawl lỗi")
	}))
	defer srv.Close()

	withCrawlURL(t, func(rawURL string) (string, string, error) {
		return "", "", fmt.Errorf("tải trang thất bại: timeout")
	})

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	_, err := a.SendMessage(0, "xem giúp https://example.com/loi", 0)
	if err == nil {
		t.Fatal("expected error khi crawl thất bại")
	}

	detail, err := a.history.GetConversation(1, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 1 || detail.Messages[0].Role != "user" {
		t.Fatalf("message lỗi không được lưu, chỉ còn message user: %+v", detail.Messages)
	}
}

func TestSendMessageWithURLVaFile_CaHaiNguonThamKhao(t *testing.T) {
	var lastChatBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lastChatBody = string(body)
		_, _ = w.Write([]byte(sseChat("trả lời kết hợp")))
	}))
	defer srv.Close()

	withCrawlURL(t, func(rawURL string) (string, string, error) {
		return "Tiêu đề trang", "Nội dung trang web.", nil
	})

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	fileID := seedTestFile(t, a, "bao-cao.docx", "Doanh thu quý 4 đạt 4.82 tỷ đồng.")

	if _, err := a.SendMessage(0, "so sánh https://example.com với báo cáo", fileID); err != nil {
		t.Fatalf("send message: %v", err)
	}
	if !strings.Contains(lastChatBody, "Nội dung trang web.") || !strings.Contains(lastChatBody, "Doanh thu quý 4") {
		t.Fatalf("expected cả 2 nguồn tham khảo trong request, got: %s", lastChatBody)
	}
}

// TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua (K3-03): câu hỏi có cả URL lỗi và file đính
// kèm hợp lệ — lỗi crawl phải chặn toàn bộ SendMessage, không được âm thầm bỏ qua phần URL rồi
// trả lời chỉ dựa vào file.
func TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("không được gọi model khi crawl lỗi, dù có file đính kèm")
	}))
	defer srv.Close()

	withCrawlURL(t, func(rawURL string) (string, string, error) {
		return "", "", fmt.Errorf("tải trang thất bại: timeout")
	})

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	fileID := seedTestFile(t, a, "bao-cao.docx", "Doanh thu quý 4 đạt 4.82 tỷ đồng.")

	_, err := a.SendMessage(0, "so sánh https://example.com/loi với báo cáo", fileID)
	if err == nil {
		t.Fatal("expected error khi crawl thất bại dù có file đính kèm")
	}

	detail, err := a.history.GetConversation(1, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 1 || detail.Messages[0].Role != "user" {
		t.Fatalf("message lỗi không được lưu, chỉ còn message user: %+v", detail.Messages)
	}
}

// TestSendMessageWithGeneratedFileMarker (V-06, T007): response LLM có chỉ báo file kết quả →
// ChatReply.GeneratedFile đúng tên, Message.Content đã lưu không còn chỉ báo.
func TestSendMessageWithGeneratedFileMarker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("## Tóm tắt\n\nNội dung thật.\n<!--sora-file:tom-tat.md-->")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "tạo giúp tôi 1 file tổng hợp", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.GeneratedFile == nil || reply.GeneratedFile.Name != "tom-tat.md" {
		t.Fatalf("expected GeneratedFile.Name = tom-tat.md, got %+v", reply.GeneratedFile)
	}
	if strings.Contains(reply.Message.Content, "sora-file") {
		t.Fatalf("Message.Content không được còn chỉ báo, got %q", reply.Message.Content)
	}

	// V2-02: nội dung LƯU trong DB giờ là JSON mảng block (không còn chỉ báo text thô) — để mở
	// lại hội thoại còn tái tạo được generatedFile; chỉ `App.GetConversation` (qua IPC) mới tách
	// ra Content/GeneratedFile, repo thô thì vẫn là JSON nguyên dạng.
	rawDetail, err := a.history.GetConversation(reply.Message.ConversationID, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	rawLast := rawDetail.Messages[len(rawDetail.Messages)-1]
	if !strings.Contains(rawLast.Content, `"type":"file"`) || !strings.Contains(rawLast.Content, `"filename":"tom-tat.md"`) {
		t.Fatalf("nội dung lưu trong DB phải là JSON block có file kết quả, got %q", rawLast.Content)
	}

	detail, err := a.GetConversation(reply.Message.ConversationID, 0, 0)
	if err != nil {
		t.Fatalf("App.GetConversation: %v", err)
	}
	last := detail.Messages[len(detail.Messages)-1]
	if strings.Contains(last.Content, "sora-file") {
		t.Fatalf("App.GetConversation phải tách chỉ báo khỏi nội dung, got %q", last.Content)
	}
	if last.GeneratedFile == nil || last.GeneratedFile.Name != "tom-tat.md" {
		t.Fatalf("App.GetConversation phải tái tạo đúng GeneratedFile, got %+v", last.GeneratedFile)
	}
}

// TestSendMessageWithoutGeneratedFileMarker (V-06, T007): response LLM bình thường (không có
// chỉ báo) → ChatReply.GeneratedFile nil, nội dung giữ nguyên.
func TestSendMessageWithoutGeneratedFileMarker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat("Hôm nay là thứ Ba.")))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "hôm nay là thứ mấy?", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.GeneratedFile != nil {
		t.Fatalf("expected GeneratedFile nil, got %+v", reply.GeneratedFile)
	}
	if reply.Message.Content != "Hôm nay là thứ Ba." {
		t.Fatalf("expected nội dung giữ nguyên, got %q", reply.Message.Content)
	}
}

// TestSendMessageWithJSONBlockReply (V2-02): response LLM đúng định dạng mới (mảng JSON block)
// → ChatReply.Blocks/GeneratedFile/Message.Content đúng, không còn cú pháp JSON lộ ra ngoài.
func TestSendMessageWithJSONBlockReply(t *testing.T) {
	jsonReply := `[{"type":"text","content":"Đây là tóm tắt."},{"type":"file","content":"","filename":"tom-tat.md"}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat(jsonReply)))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "tạo giúp tôi 1 file tổng hợp", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.GeneratedFile == nil || reply.GeneratedFile.Name != "tom-tat.md" {
		t.Fatalf("expected GeneratedFile.Name = tom-tat.md, got %+v", reply.GeneratedFile)
	}
	if reply.Message.Content != "Đây là tóm tắt." {
		t.Fatalf("expected Content chỉ gồm phần text, got %q", reply.Message.Content)
	}
	if len(reply.Blocks) != 2 {
		t.Fatalf("expected 2 block, got %+v", reply.Blocks)
	}
}

// TestSendMessageWithMalformedJSONWhenFileExpected (V2-02): response LLM sai định dạng JSON
// khi lẽ ra phải tạo file (model không tuân theo hướng dẫn) → fallback 1 block text nguyên
// văn, không lỗi/crash (FR-003).
func TestSendMessageWithMalformedJSONWhenFileExpected(t *testing.T) {
	broken := `[{"type":"text","content":"thiếu ngoặc đóng"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sseChat(broken)))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "tạo giúp tôi 1 file tổng hợp", 0)
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if reply.GeneratedFile != nil {
		t.Fatalf("expected GeneratedFile nil khi JSON hỏng, got %+v", reply.GeneratedFile)
	}
	if reply.Message.Content != broken {
		t.Fatalf("expected fallback giữ nguyên văn, got %q", reply.Message.Content)
	}
}

// H-01: tiêu đề hội thoại tự sinh phải cắt theo rune (không byte) và trim khoảng trắng,
// tránh vỡ ký tự UTF-8 đa-byte (tiếng Việt có dấu).
func TestSaveMessageTitleCatTheoRuneKhongVoUTF8(t *testing.T) {
	a := newTestApp(t)

	// 1 chữ "ệ" chiếm nhiều byte nhưng 1 rune; lặp để vượt 80 rune.
	content := strings.Repeat("Xin chào các bạn, tôi muốn hỏi về vấn đề ", 5)
	msg, err := a.SaveMessage(0, "user", content)
	if err != nil {
		t.Fatalf("save message: %v", err)
	}

	conv, err := a.GetConversation(msg.ConversationID, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}

	wantRunes := []rune(content)[:80]
	if conv.Conversation.Title != string(wantRunes) {
		t.Fatalf("expected title cắt đúng 80 rune %q, got %q", string(wantRunes), conv.Conversation.Title)
	}
	if !utf8.ValidString(conv.Conversation.Title) {
		t.Fatalf("title vỡ UTF-8: %q", conv.Conversation.Title)
	}
}

func TestSaveMessageTitleTrimKhoangTrangDauCuoi(t *testing.T) {
	a := newTestApp(t)

	msg, err := a.SaveMessage(0, "user", "  \n hỏi gì đó \n\n  ")
	if err != nil {
		t.Fatalf("save message: %v", err)
	}

	conv, err := a.GetConversation(msg.ConversationID, 0, 0)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if conv.Conversation.Title != "hỏi gì đó" {
		t.Fatalf("expected title đã trim, got %q", conv.Conversation.Title)
	}
}
