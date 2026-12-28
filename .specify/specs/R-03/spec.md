# Spec: R-03

**Mã PBI**: R-03
**Hạng mục lộ trình**: R-03

## Mô tả

Hiện khối "đang xử lý" cho mọi câu hỏi, kể cả chat tự do (không chọn file ngữ cảnh) — trước đây `ProcessingSteps` chỉ emit khi có `fileID` (A-05).

- Phạm vi: BE+FE
- Giờ ước lượng: 2
- Phụ thuộc: M-03 (✅), A-05 (✅)
- Tiêu chí xong: Hỏi câu hỏi không chọn file → vẫn hiện khối "đang xử lý" tối thiểu 1 bước (ví dụ "Soạn câu trả lời" doing→done) trong lúc chờ LLM, không chỉ khi có file ngữ cảnh.

## Hiện trạng

`App.SendMessage` (app/core/app.go) chỉ gọi `emitProcessingStep("Soạn câu trả lời", ...)` khi `fileID != 0`. FE (`useChat.ts`) chỉ render `ProcessingSteps` khi `processingSteps` không rỗng — không cần đổi gì ở FE vì logic lắng nghe event đã tổng quát (không điều kiện theo fileID).

## Giải pháp (tối thiểu)

Bỏ điều kiện `if fileID != 0` quanh 2 lệnh emit "Soạn câu trả lời" (doing/done) trong `SendMessage` — luôn phát bất kể có file hay không. Không đổi tham số/kiểu trả về của `SendMessage` (giữ nguyên hợp đồng IPC).

## Ngoài phạm vi

- Không thêm bước mới ngoài "Soạn câu trả lời" cho nhánh chat tự do.
- Không đổi UI `ProcessingSteps.vue`.
