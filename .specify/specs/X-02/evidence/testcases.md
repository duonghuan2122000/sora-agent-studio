# Bằng chứng test: X-02 — State lỗi thật cho câu hỏi

## T007 — `useChat.spec.ts`: phân loại lỗi + retry

- "phân loại lỗi mạng theo nội dung message": lỗi `"không kết nối được: dial tcp lỗi"` → `errorKind.value === 'network'`. **PASS**.
- "phân loại lỗi không xác định": lỗi `"server trả về lỗi 500"` → `errorKind.value === 'unknown'`. **PASS**.
- "retry() gửi lại đúng câu hỏi/fileID vừa thất bại, không thêm message user mới": gửi câu hỏi với `fileID=9` → lỗi mạng (`errorKind='network'`, 1 message user); `retry()` → `SendMessage` gọi lại với đúng `(0, 'câu hỏi về file', 9)`, có thêm đúng 1 message assistant (không thêm user mới), `errorKind`/`error` về `null`. **PASS**.
- "retry() không làm gì khi chưa từng có lỗi": `SendMessage` không bị gọi. **PASS**.

## T008 — `HoiDapView.spec.ts`: thẻ lỗi + nút Thử lại trong UI

- "hiện thẻ lỗi không xác định và giữ nguyên câu hỏi khi SendMessage thất bại": lỗi `"gọi model thất bại"` → hiện `.sora-chat-error-card--unknown` chứa đúng message, vẫn giữ đúng 1 `.sora-chat-bubble`. **PASS**.
- "hiện thẻ lỗi mạng khi SendMessage thất bại vì mất kết nối": lỗi `"không kết nối được: dial tcp lỗi"` → hiện `.sora-chat-error-card--network`. **PASS**.
- "bấm Thử lại trên thẻ lỗi → gửi lại đúng câu hỏi, không thêm bong bóng trùng": lần gọi đầu reject (lỗi mạng), lần gọi tiếp theo resolve → bấm `.sora-chat-error-card__retry` → `SendMessage` được gọi lại đúng `(0, 'Câu hỏi lỗi mạng', 0)`, thẻ lỗi biến mất, tổng `.sora-chat-bubble` tăng từ 1 lên 2 (không trùng lặp câu hỏi). **PASS**.

## Ghi chú

- 1 test pre-existing fail không liên quan X-02 vẫn còn (`hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`), đã xác nhận từ các hạng mục trước (PR #82/X-01) — không thuộc phạm vi X-02, không sửa.
- Không sửa BE (`app/core`) — toàn bộ X-02 chỉ chạm FE (`app/ui`), phân loại lỗi dựa trên chuỗi con có sẵn trong message lỗi BE đã trả từ trước (không đổi hợp đồng `SendMessage`).
- `vue-tsc --noEmit`: sạch. `eslint .`: sạch (không log, không warning).
- Không chụp ảnh/agent-browser: hành vi đã được phủ đầy đủ qua test DOM (hiện/ẩn đúng loại thẻ lỗi, click nút Thử lại, không trùng bong bóng câu hỏi) — dựng full Wails + LLM thật để chụp 1 ảnh không cần thiết cho phạm vi thuần-FE này.

## Tổng kết chạy test

```
 Test Files  1 failed | 24 passed (25)
      Tests  1 failed | 102 passed (103)
```

(1 fail là pre-existing, không liên quan X-02 — xem ghi chú trên. Log đầy đủ: `evidence/vitest.txt`.)
