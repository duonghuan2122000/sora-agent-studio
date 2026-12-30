// Package types định nghĩa các type/const/enum dùng chung giữa core (Go) và ui (Vue)
// qua IPC. Mỗi type ở đây PHẢI có bản sao tương ứng trong app/ui/src/shared/types.ts.
//
// Quy ước thêm type mới:
//  1. Định nghĩa struct/const ở đây trước, dùng tag `json:"..."` camelCase để khớp
//     dữ liệu JSON gửi qua IPC.
//  2. Thêm interface/type tương ứng trong app/ui/src/shared/types.ts, cùng tên field.
//  3. Không định nghĩa lặp type dùng chung ở nơi khác trong app/core hay app/ui.
package types

// ExampleContract là struct ví dụ minh hoạ quy ước — xoá khi có type thật đầu tiên.
type ExampleContract struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ModelConnection mô tả một kết nối tới model provider (bảng model_connections).
// Lưu ý bảo mật: APIKey ở struct này luôn là plaintext (dùng cho form/IPC); khi
// lưu vào SQLite, api_key được mã hoá tại rest bằng AES-256-GCM (xem S-08,
// app/core/internal/crypto), giải mã lại khi đọc ra qua connections.Repository.
type ModelConnection struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	BaseURL        string `json:"baseUrl"`
	APIKey         string `json:"apiKey"`
	DefaultModelID string `json:"defaultModelId"`
	AuthHeader     string `json:"authHeader"`
	IsDefault      bool   `json:"isDefault"`
	// AvailableModels là danh sách model đã tải lần gần nhất qua ListRemoteModels (R-06),
	// lưu lại để hiển thị ngay khi mở lại trang Cài đặt, không cần tải lại.
	AvailableModels []RemoteModel `json:"availableModels"`
}

// ConnectionTestResult là kết quả gọi thử một kết nối model qua IPC TestConnection (S-04).
type ConnectionTestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// RemoteModel mô tả một model lấy được từ IPC ListRemoteModels (S-05) — kết quả gọi
// GET {base_url}/models của provider. ID là mã model gốc, DisplayName là tên hiển thị
// (mặc định = ID, FE cho sửa trước khi lưu làm defaultModelId của kết nối).
type RemoteModel struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

// Conversation mô tả một phiên hội thoại (bảng conversations).
type Conversation struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// Message mô tả một tin nhắn trong một phiên hội thoại (bảng messages).
type Message struct {
	ID             int64          `json:"id"`
	ConversationID int64          `json:"conversationId"`
	Role           string         `json:"role"`
	Content        string         `json:"content"`
	CreatedAt      string         `json:"createdAt"`
	GeneratedFile  *GeneratedFile `json:"generatedFile,omitempty"`
	Blocks         []MessageBlock `json:"blocks,omitempty"`
}

// ConversationDetail gộp Conversation và toàn bộ Message của nó, dùng cho
// kết quả GetConversation qua IPC.
type ConversationDetail struct {
	Conversation Conversation `json:"conversation"`
	Messages     []Message    `json:"messages"`
	HasMore      bool         `json:"hasMore"`
}

// ContextUsage mô tả số token đã dùng/tổng số token khả dụng của model đang chọn,
// cộng dồn toàn bộ lịch sử hội thoại tính tới lượt chat vừa gửi (X-01).
type ContextUsage struct {
	Used  int64 `json:"used"`
	Total int64 `json:"total"`
}

// ChatReply là kết quả trả về của SendMessage: message assistant đã lưu kèm
// ContextUsage mới nhất của phiên hội thoại (X-01).
type ChatReply struct {
	Message       Message        `json:"message"`
	ContextUsage  ContextUsage   `json:"contextUsage"`
	CrawledPage   *CrawledPage   `json:"crawledPage,omitempty"`
	GeneratedFile *GeneratedFile `json:"generatedFile,omitempty"`
	Blocks        []MessageBlock `json:"blocks,omitempty"`
}

// GeneratedFile đánh dấu câu trả lời của AI là nội dung file kết quả (ví dụ markdown),
// nhận diện qua MessageBlock loại "file" (V2-02, trước đó là chỉ báo
// <!--sora-file:ten-file.md--> ở cuối response LLM — V-06) — thay heuristic đoán ý định
// theo từ khoá câu hỏi ở FE (V-05).
type GeneratedFile struct {
	Name string `json:"name"`
}

// Loại của một MessageBlock (V2-01/V2-02).
const (
	BlockTypeText = "text"
	BlockTypeFile = "file"
)

// MessageBlock là một phần nội dung của tin nhắn: đoạn text thường, hoặc file kết quả
// AI tự sinh (FileName chỉ có ý nghĩa khi Type == BlockTypeFile) — thay cho chỉ báo
// marker-in-text cũ (V-06), nguồn sự thật cho cả cách lưu trữ (internal/history) lẫn
// hợp đồng IPC trả về FE (ChatReply.Blocks).
type MessageBlock struct {
	Type     string `json:"type"`
	Content  string `json:"content"`
	FileName string `json:"filename,omitempty"`
}

// CrawledPage mang nội dung trang web đã crawl cho câu trả lời (K-06), để FE hiện lại
// khối "Nội dung đã lấy từ <url>".
type CrawledPage struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// ChatStreamChunkEvent là payload của event ChatStreamChunk (R-04): một đoạn nội dung
// (Delta) mới nhận được từ model trong lúc SendMessage đang chạy, kèm ConversationID để
// FE khớp đúng bong bóng chat đang chờ.
type ChatStreamChunkEvent struct {
	ConversationID int64  `json:"conversationId"`
	Delta          string `json:"delta"`
}

// ChatStreamDoneEvent là payload của event ChatStreamDone (R-04): phát đúng 1 lần ngay
// trước khi SendMessage trả về thành công, Reply giống hệt giá trị SendMessage trả về.
type ChatStreamDoneEvent struct {
	ConversationID int64     `json:"conversationId"`
	Reply          ChatReply `json:"reply"`
}

// FileRecord mô tả metadata một file đã nạp vào phiên làm việc (bảng files, F-05).
// FileType là "excel", "docx" hoặc "pdf" — chọn theo đuôi file lúc nạp.
type FileRecord struct {
	ID        int64  `json:"id"`
	Path      string `json:"path"`
	Name      string `json:"name"`
	FileType  string `json:"fileType"`
	CreatedAt string `json:"createdAt"`
}

// HighlightCard là một chỉ số nổi bật trong panel "Chỉ số nổi bật" (A-06),
// ví dụ {Label: "Doanh thu Q4", Value: "4.82 tỷ ₫", Note: "↑ 12.4% so với Q3"}.
type HighlightCard struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

// HighlightResult là kết quả IPC AnalyzeHighlights: danh sách chỉ số nổi bật LLM
// tóm tắt từ nội dung .md đã convert của file Excel (A-06).
type HighlightResult struct {
	Cards []HighlightCard `json:"cards"`
}

// ProcessingStepStatus là trạng thái của một bước trong ProcessingStepEvent (A-05).
type ProcessingStepStatus string

const (
	ProcessingStepDoing ProcessingStepStatus = "doing"
	ProcessingStepDone  ProcessingStepStatus = "done"
)

// ProcessingStepEvent là payload của event ChatProcessingStep — một bước xử lý thật
// trong App.SendMessage khi câu hỏi có chọn file làm ngữ cảnh (A-05).
type ProcessingStepEvent struct {
	Step   string               `json:"step"`
	Status ProcessingStepStatus `json:"status"`
}

// UpdateCheckResult là kết quả IPC CheckForUpdate (U-06) — cũng là payload của
// event UpdateAvailable khi Available = true. Khi Available = false, Version
// và DownloadURL rỗng (đã là bản mới nhất).
type UpdateCheckResult struct {
	Available   bool   `json:"available"`
	Version     string `json:"version"`
	DownloadURL string `json:"downloadUrl"`
}
