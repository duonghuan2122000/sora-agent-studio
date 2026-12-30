// Type/const/enum dùng chung giữa ui (Vue) và core (Go) qua IPC.
// Mỗi type ở đây PHẢI có bản sao tương ứng trong app/core/pkg/types/types.go.
//
// Quy ước thêm type mới:
//  1. Định nghĩa interface/type ở đây, cùng tên field (camelCase) với struct Go tương ứng.
//  2. Thêm struct tương ứng trong app/core/pkg/types/types.go, dùng tag json camelCase.
//  3. Không định nghĩa lặp type dùng chung ở nơi khác trong app/ui hay app/core.

// ExampleContract là type ví dụ minh hoạ quy ước — xoá khi có type thật đầu tiên.
export interface ExampleContract {
  id: string;
  name: string;
}

/**
 * ModelConnection mô tả một kết nối tới model provider (bảng model_connections).
 * Lưu ý bảo mật: apiKey hiện lưu plaintext trong SQLite local — TODO mã hoá tại rest.
 */
export interface ModelConnection {
  id: number;
  name: string;
  baseUrl: string;
  apiKey: string;
  defaultModelId: string;
  authHeader: string;
  isDefault: boolean;
  /** Danh sách model đã tải lần gần nhất qua ListRemoteModels (R-06), lưu lại để hiển thị
   * ngay khi mở lại trang Cài đặt, không cần tải lại. */
  availableModels: RemoteModel[];
}

/** ConnectionTestResult là kết quả gọi thử một kết nối model qua IPC TestConnection (S-04). */
export interface ConnectionTestResult {
  ok: boolean;
  message: string;
}

/**
 * RemoteModel mô tả một model lấy được từ IPC ListRemoteModels (S-05) — kết quả gọi
 * GET {base_url}/models của provider. displayName mặc định = id, cho sửa trước khi lưu.
 */
export interface RemoteModel {
  id: string;
  displayName: string;
}

/** Conversation mô tả một phiên hội thoại (bảng conversations). */
export interface Conversation {
  id: number;
  title: string;
  createdAt: string;
  updatedAt: string;
}

/** Message mô tả một tin nhắn trong một phiên hội thoại (bảng messages). */
export interface Message {
  id: number;
  conversationId: number;
  role: string;
  content: string;
  createdAt: string;
  generatedFile?: GeneratedFile;
  blocks?: MessageBlock[];
}

/** ConversationDetail gộp Conversation và toàn bộ Message của nó, dùng cho GetConversation. */
export interface ConversationDetail {
  conversation: Conversation;
  messages: Message[];
  hasMore: boolean;
}

/**
 * ContextUsage mô tả số token đã dùng/tổng số token khả dụng của model đang chọn,
 * cộng dồn toàn bộ lịch sử hội thoại tính tới lượt chat vừa gửi (X-01).
 */
export interface ContextUsage {
  used: number;
  total: number;
}

/** ChatReply là kết quả trả về của IPC SendMessage: message assistant kèm ContextUsage mới nhất (X-01). */
export interface ChatReply {
  message: Message;
  contextUsage: ContextUsage;
  crawledPage?: CrawledPage;
  generatedFile?: GeneratedFile;
  blocks?: MessageBlock[];
}

/** CrawledPage mang nội dung trang web đã crawl cho câu trả lời (K-06). */
export interface CrawledPage {
  url: string;
  title: string;
  content: string;
}

/** GeneratedFile đánh dấu câu trả lời AI là nội dung file kết quả, nhận diện qua MessageBlock
 * loại "file" (V2-02, trước đó là chỉ báo <!--sora-file:ten-file.md--> cuối response — V-06). */
export interface GeneratedFile {
  name: string;
}

/** Loại của một MessageBlock (V2-01/V2-02). */
export const BLOCK_TYPE_TEXT = 'text';
export const BLOCK_TYPE_FILE = 'file';

/** MessageBlock là một phần nội dung của tin nhắn: đoạn text thường, hoặc file kết quả AI tự
 * sinh (filename chỉ có ý nghĩa khi type === BLOCK_TYPE_FILE) — thay cho chỉ báo marker-in-text
 * cũ (V-06). */
export interface MessageBlock {
  type: string;
  content: string;
  filename?: string;
}

/** Payload event CHAT_STREAM_CHUNK (R-04): một đoạn nội dung mới nhận được từ model. */
export interface ChatStreamChunkEvent {
  conversationId: number;
  delta: string;
}

/** Payload event CHAT_STREAM_DONE (R-04): phát đúng 1 lần khi SendMessage trả về thành công. */
export interface ChatStreamDoneEvent {
  conversationId: number;
  reply: ChatReply;
}

/** FileRecord mô tả metadata một file đã nạp vào phiên làm việc (bảng files, F-05). */
export interface FileRecord {
  id: number;
  path: string;
  name: string;
  fileType: string;
  createdAt: string;
}

/**
 * HighlightCard là một chỉ số nổi bật trong panel "Chỉ số nổi bật" (A-06), ví dụ
 * {label: "Doanh thu Q4", value: "4.82 tỷ ₫", note: "↑ 12.4% so với Q3"}.
 */
export interface HighlightCard {
  label: string;
  value: string;
  note: string;
}

/** HighlightResult là kết quả IPC AnalyzeHighlights (A-06). */
export interface HighlightResult {
  cards: HighlightCard[];
}

/** Trạng thái của một bước trong ProcessingStepEvent (A-05). */
export type ProcessingStepStatus = "doing" | "done" | "pending";

/** Một bước hiển thị trong component ProcessingSteps (M-03). */
export interface ProcessingStep {
  label: string;
  status: ProcessingStepStatus;
}

/** Payload của event CHAT_PROCESSING_STEP — một bước xử lý thật trong SendMessage khi
 * câu hỏi có chọn file làm ngữ cảnh (A-05). */
export interface ProcessingStepEvent {
  step: string;
  status: "doing" | "done";
}

/** Kết quả IPC CheckForUpdate (U-06) — cũng là payload của event UPDATE_AVAILABLE
 * khi available = true. Khi available = false, version và downloadUrl rỗng. */
export interface UpdateCheckResult {
  available: boolean;
  version: string;
  downloadUrl: string;
}
