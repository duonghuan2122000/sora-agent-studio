// Hợp đồng event khung dùng chung giữa UI (Vue) và Core (Go).
//
// Quy ước khi thêm hằng số event mới:
// 1. Tên hằng số TS dùng UPPER_SNAKE_CASE (vd: CONVERSATION_CREATED).
// 2. Giá trị chuỗi dùng dạng "domain:action" (vd: "conversation:created") để tránh đụng tên
//    khi số lượng event tăng lên.
// 3. Không hard-code chuỗi tên event ở nơi gọi On/Emit (@wailsio/runtime) — luôn
//    dùng hằng số ở đây.
// 4. Mỗi hằng số thêm ở file này PHẢI thêm hằng số tương ứng (cùng giá trị chuỗi) ở
//    app/core/pkg/events/events.go, đặt tên theo PascalCase.

/** Hằng số ví dụ minh hoạ quy ước trên — không dùng trong code thật. */
export const EXAMPLE_EVENT = "example:event";

/** Phát khi UploadFile bắt đầu đọc nội dung một file (F-05). */
export const FILE_PARSING_STARTED = "file:parsing-started";

/** Phát khi UploadFile đọc nội dung file xong, thành công hoặc lỗi (F-05). */
export const FILE_PARSING_DONE = "file:parsing-done";

/** Phát từng mốc xử lý thật trong SendMessage (A-05); chat tự do có tối thiểu 1 bước (R-03). */
export const CHAT_PROCESSING_STEP = "chat:processing-step";

/** Phát mỗi khi SendMessage nhận được 1 đoạn nội dung mới từ model đang sinh (R-04). */
export const CHAT_STREAM_CHUNK = "chat:stream-chunk";

/** Phát đúng 1 lần ngay trước khi SendMessage trả về thành công (R-04). */
export const CHAT_STREAM_DONE = "chat:stream-done";

/** Phát khi CheckForUpdate (U-06) phát hiện bản phát hành mới hơn version hiện tại. */
export const UPDATE_AVAILABLE = "update:available";

/** Phát khi click OS notification (T-05); FE lắng nghe để tự focus đúng hội thoại (T-06). */
export const FOCUS_CONVERSATION = "focus:conversation";
