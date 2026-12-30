# Lộ trình triển khai v3 — Memory (bộ nhớ dài hạn cho app)

Đi kèm [lộ trình v1](lo-trinh.md) và [lộ trình v2](lo-trinh-v2.md) (không sửa 2 file đó — các hạng mục dưới đây là lộ trình bổ sung cho tính năng Memory). Theo đúng nguyên tắc chia việc ở `lo-trinh.md` mục 1: mỗi hạng mục dưới 4 giờ, một PR nhỏ hoàn thiện cả thi công lẫn test.

## 1. Bối cảnh & research

**Vấn đề**: hiện tại mỗi hội thoại chỉ có lịch sử tin nhắn của chính nó (`internal/history`, cắt bớt theo `PG` — xem `lo-trinh-v2.md`). App không nhớ gì về người dùng/sở thích/ràng buộc giữa các hội thoại khác nhau — mỗi lần mở hội thoại mới là bắt đầu lại từ đầu.

**Các bên đang xử lý ra sao**:

- **ChatGPT Memory**: hai cơ chế song song — (a) người dùng tự yêu cầu "nhớ giúp tôi X" → lưu thẳng ngay; (b) sau mỗi phiên, model tự trích các fact đáng nhớ (sở thích, ràng buộc, thông tin cá nhân lặp lại) thành các dòng ngắn, lưu vào **một kho riêng tách khỏi transcript gốc**, có bước dedupe/cập nhật khi fact mới mâu thuẫn fact cũ. Người dùng xem/sửa/xoá được từng dòng trong Settings.
- **Mem0 / MemGPT (Letta)**: tách hai tầng — "core memory" (vài trăm token, luôn nhét thẳng vào system prompt mọi lượt chat) và "archival memory" (kho lớn hơn, chỉ truy xuất bằng vector search khi câu hỏi hiện tại cần) — tránh nhét toàn bộ lịch sử thô vào context.
- **Điểm chung giữa các bên**:
  1. Memory **không phải** lưu nguyên transcript — là bản **tóm tắt/fact đã chưng cất**, ngắn, có cấu trúc (mỗi fact một dòng/entry).
  2. Việc chưng cất chạy **nền, định kỳ hoặc theo ngưỡng** (sau N lượt chat, hoặc khi hội thoại idle một khoảng) — không chặn luồng chat chính, không tốn thêm 1 lượt gọi LLM mỗi câu hỏi.
  3. Luôn **cho người dùng xem và sửa/xoá tay** — model trích sai/thừa là chuyện thật, cần có đường thoát.
  4. Có bước **merge/dedupe** khi tổng hợp lần sau phát hiện fact mới trùng hoặc mâu thuẫn fact cũ, không cộng dồn vô hạn.

**Giải pháp chọn cho Sora Agent Studio** (tận dụng hạ tầng sẵn có — `internal/settings` cho cấu hình, `internal/history` cho việc đọc lịch sử hội thoại, `internal/llm.Chat` cho việc gọi model tóm tắt, pattern migration `.sql` đã có):

- Mức 1 (bắt buộc, lõi tính năng): bảng + CRUD memory, job tổng hợp theo ngưỡng số lượt tin nhắn (đơn giản, không cần scheduler/cron thật), nạp memory vào system prompt mỗi `SendMessage`, UI xem/sửa/xoá/bật-tắt trong Cài đặt.
- Ngoài phạm vi (không làm ở lộ trình này): vector search/embedding riêng cho memory (dự án đã có `internal/embedding` cho file, không tái dùng ở đây vì số lượng memory nhỏ, nạp hết vào system prompt là đủ — chỉ cân nhắc lại nếu memory phình to hàng trăm dòng); memory theo multi-user (app hiện là single-user local).

## 2. Làn mới: `MEM` — Memory (tổng hợp & ghi nhớ giữa các hội thoại)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `MEM` — Memory | Bảng + CRUD memory, job tổng hợp định kỳ từ lịch sử hội thoại, nạp memory vào system prompt, màn hình quản lý trong Cài đặt | Research ở mục 1 (ChatGPT Memory, Mem0/MemGPT) |

**Phụ thuộc vào lộ trình v1/v2**: `N-02` (hđ, hợp đồng DB/migration runner), `M-08` (gọi LLM cơ bản), `M-09` (system prompt), `S-01` (khung Cài đặt) phải `✅` trước khi bắt đầu làn `MEM`.

**Quy ước file riêng cho làn `MEM`** (tránh xung đột với làn khác):

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/memory/` | Package riêng cho CRUD + job tổng hợp, không sửa `internal/history`/`internal/llm` ngoài phần đọc API công khai đã có |
| `app/core/database/migrations/` | Chỉ thêm file migration mới (`memories`), không sửa migration làn khác |
| `app/ui/src/views/CaiDatView.vue` | Chỉ thêm 1 tab/section "Memory" mới, không sửa tab khác |
| `app/ui/src/components/sora-memory-*` | Component riêng cho danh sách/sửa memory |

## 3. Các hạng mục

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| MEM-01 | Bảng `memories` (migration `.sql`: `id, content, source_conversation_id, created_at, updated_at`) + CRUD trong `internal/memory` (`List`, `Create`, `Update`, `Delete`) | BE | 2 | N-02 (hđ) | Unit test CRUD qua SQLite in-memory/tmp file; `Delete` xoá đúng 1 dòng, `List` trả theo thứ tự `updated_at` giảm dần |
| MEM-02 | Đếm số lượt tin nhắn mới của một hội thoại kể từ lần tổng hợp gần nhất (dùng `internal/history` đọc số message, lưu mốc đã tổng hợp qua `internal/settings` theo `conversation_id`); khi vượt ngưỡng cấu hình (mặc định 10 lượt) → đánh dấu hội thoại "cần tổng hợp" | BE | 2 | MEM-01, S-0x (hđ, nơi lưu ngưỡng nếu cho cấu hình — mặc định cứng nếu chưa có UI) | Unit test: hội thoại có đúng ngưỡng tin nhắn mới → trả `true` "cần tổng hợp"; dưới ngưỡng → `false`; sau khi tổng hợp xong mốc được cập nhật, không bị tính lại các tin nhắn cũ |
| MEM-03 | Job tổng hợp: khi một hội thoại "cần tổng hợp" (MEM-02), gọi `internal/llm.Chat` với prompt tóm tắt + trích fact đáng nhớ từ các tin nhắn mới, kèm danh sách memory hiện có để model tự merge/cập nhật (sửa memory cũ thay vì thêm trùng) hoặc thêm memory mới; ghi kết quả qua `internal/memory` (MEM-01); chạy bất đồng bộ ngay sau khi `SendMessage` trả lời xong (không chặn phản hồi cho người dùng) | BE | 3 | MEM-01, MEM-02, M-08 | Unit test với mock LLM: fact mới không trùng → `Create` thêm memory mới; fact mâu thuẫn memory cũ (vd đổi sở thích) → `Update` memory cũ thay vì tạo thêm dòng; lỗi gọi LLM không làm crash `SendMessage` (job chạy nền, log lỗi) |
| MEM-04 | Nạp toàn bộ memory đang có vào system prompt mỗi `SendMessage` (M-09) — ghép ngay sau phần system prompt gốc, trước lịch sử hội thoại; nếu không có memory nào thì không thêm đoạn nào (giữ nguyên prompt như hiện tại) | BE | 1 | MEM-01, M-09 | Unit test: có memory → `chatHistory` gửi lên LLM chứa đúng nội dung memory trong system message; không có memory → system message giữ nguyên như trước khi có `MEM-04` |
| MEM-05 | FE: thêm section "Memory" trong `CaiDatView.vue` — danh sách memory (nội dung + thời gian cập nhật), sửa nội dung tay, xoá từng dòng, công tắc bật/tắt toàn bộ tính năng memory (khi tắt: MEM-03 không chạy job mới, MEM-04 không nạp vào prompt) | FE | 3 | MEM-01, MEM-04, S-01 | Sửa 1 memory qua UI → lưu đúng DB thật, hiện lại đúng nội dung mới; xoá 1 memory → biến mất khỏi danh sách và không còn trong system prompt lượt chat kế tiếp; tắt công tắc → tạm dừng cả tổng hợp lẫn nạp prompt |

## 4. Checklist tiến độ thi công

### Làn MEM — Memory

- [ ] MEM-01 — Bảng `memories` + CRUD
- [ ] MEM-02 — Đếm ngưỡng lượt tin nhắn cần tổng hợp
- [ ] MEM-03 — Job tổng hợp (trích + merge fact mới qua LLM, chạy nền)
- [ ] MEM-04 — Nạp memory vào system prompt
- [ ] MEM-05 — FE màn hình quản lý memory trong Cài đặt
