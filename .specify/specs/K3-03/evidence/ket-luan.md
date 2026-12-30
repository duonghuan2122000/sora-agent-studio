# Kết luận K3-03

Giả thuyết ban đầu của lane `K3` ("`SendMessage` đang để lỗi crawl lọt qua im lặng") **không
đúng** cho trường hợp crawl thực sự thất bại. Đã xác nhận bằng test (BE + FE), không cần sửa code:

- **BE** (`K-05`): `buildURLContextMessages` bọc lỗi crawl, `SendMessage` trả lỗi ngay, không
  gọi LLM, không lưu message assistant — kể cả khi câu hỏi có đồng thời file đính kèm hợp lệ
  (test mới `TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua`, trước đây **chưa có** coverage
  cho tổ hợp này, nay đã thêm và pass).
- **FE** (`X-02`): mọi lỗi `SendMessage` (gồm lỗi crawl) đi qua đúng cơ chế lỗi chung
  (`useChat.ts` → `error`/`errorKind`), và `HoiDapView.vue` truyền `chatError` (nội dung lỗi
  thật) vào `sora-chat-error-card`, không phải message mặc định chung chung (test mới trong
  `useChat.spec.ts` xác nhận bằng message mẫu giống hệt lỗi crawl thật).

**Nguyên nhân thật của bug người dùng gặp đã được xử lý xong ở `K3-02`** (crawl không lỗi, chỉ
chọn sai vùng nội dung). Lane `K3` không có "lỗi bị nuốt im lặng" nào cần sửa thêm ở BE/FE cho
trường hợp crawl thất bại thật.

**Khuyến nghị cho `K3-05`** (hạng mục kế tiếp, "FE hiện banner lỗi rõ ràng khi crawl lỗi"): khi
làm tới, nên bắt đầu bằng xác nhận tương tự (giống cách tiếp cận của `K3-01`/`K3-03`) trước khi
viết code mới — rất có thể FE đã đáp ứng đúng tiêu chí đó từ trước (xem `evidence/xac-nhan-fe.md`
của hạng mục này), và `K3-05` có thể đóng sớm chỉ với test xác nhận, không cần code mới.
