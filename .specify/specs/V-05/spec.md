# Đặc tả tính năng: File chip gọn + panel xem nội dung markdown bên phải

**Mã PBI**: V-05
**Hạng mục lộ trình**: V-05
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi câu trả lời của trợ lý là nội dung file `.md` (file đã upload/convert, hoặc AI tự sinh theo yêu cầu chat), toàn bộ nội dung hiện trực tiếp trong bong bóng chat — nội dung dài sẽ chiếm hết khung chat, khó đọc tiếp các tin nhắn khác. Tính năng này thay khối nội dung đầy đủ bằng một "file chip" gọn trong bong bóng chat; bấm vào chip mở nội dung đầy đủ ở một panel riêng bên phải khung chat.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng hỏi xem nội dung file dưới dạng markdown (hoặc yêu cầu AI tạo nội dung markdown) → câu trả lời là một file `.md` → bong bóng chat chỉ hiện 1 file chip gọn (tên/nhãn file + nút "Tải file .md"), không hiện toàn bộ nội dung → người dùng bấm vào chip → panel bên phải mở ra, hiện đầy đủ nội dung (preview đã render, có toggle xem mã nguồn thô) của đúng file vừa bấm.

### Kịch bản chấp nhận

1. Hỏi "xem nội dung file này dưới dạng markdown" (file đã convert, luồng cũ D-05) → bong bóng chat chỉ hiện file chip, không hiện nội dung đầy đủ; bấm chip → panel bên phải hiện đúng nội dung file đó (preview + toggle mã nguồn); nút "Tải file .md" trên chip vẫn tải đúng file.
2. Hỏi AI tạo nội dung markdown dài không qua upload file (luồng V-04) → bong bóng chat chỉ hiện file chip gọn kèm nút tải; bấm chip → panel bên phải hiện đúng nội dung đó.
3. Panel "Chỉ số nổi bật" đang mở, người dùng bấm 1 file chip khác → panel "Chỉ số nổi bật" đóng lại, panel nội dung file mở ra thay thế (và ngược lại: đang xem nội dung file, bấm "Xem chỉ số nổi bật" → panel nội dung file đóng, panel chỉ số mở).
4. Có nhiều file chip trong lịch sử chat (nhiều câu trả lời dạng file khác nhau) → bấm chip nào, panel hiện đúng nội dung của chip đó, không lẫn giữa các chip.

### Trường hợp biên

- Câu trả lời đang stream dở (chưa hoàn tất) — chưa hiện file chip cho tới khi hoàn tất (giữ nguyên hành vi ẩn nút tải khi đang stream đã có ở V-04).
- Khối nội dung file có lỗi (ví dụ lỗi đọc file ở D-05) — vẫn hiện rõ thông báo lỗi ngay trong bong bóng chat (không ẩn sau chip), vì lỗi cần thấy ngay không cần mở panel.
- Đóng panel bằng nút đóng (X) rồi bấm lại đúng chip đó → panel mở lại đúng nội dung cũ.

## Yêu cầu chức năng

- **FR-001**: Khi câu trả lời chứa nội dung file `.md` (nguồn từ file đã convert hoặc AI tự sinh, không có lỗi), bong bóng chat PHẢI chỉ hiện một file chip gọn (tên/nhãn + nút tải), không hiện nội dung đầy đủ của file ngay trong bong bóng.
- **FR-002**: Bấm vào file chip PHẢI mở một panel bên phải khung chat, hiện đầy đủ nội dung file đó (dạng đã render + có thể chuyển xem mã nguồn thô).
- **FR-003**: Nút "Tải file .md" gắn trên file chip PHẢI tiếp tục tải đúng nội dung file đó, không đổi hành vi so với trước.
- **FR-004**: Panel nội dung file và panel "Chỉ số nổi bật" PHẢI dùng chung một khu vực hiển thị bên phải — chỉ một trong hai được mở tại một thời điểm; mở cái này tự đóng cái kia.
- **FR-005**: Khối nội dung file bị lỗi (convert lỗi) PHẢI vẫn hiện thông báo lỗi trực tiếp trong bong bóng chat, không ẩn sau file chip.

## Tiêu chí thành công

- **SC-001**: Với câu trả lời dạng file `.md` nội dung dài, bong bóng chat chỉ chiếm không gian tương đương 1 dòng chip, không còn cuộn dài do nội dung file.
- **SC-002**: 100% các lần bấm file chip mở đúng nội dung file tương ứng ở panel bên phải, không lẫn nội dung giữa các file chip khác nhau trong cùng phiên chat.
- **SC-003**: Hành vi tải file từ chip giữ nguyên 100% so với trước khi có thay đổi (không hồi quy).

## Giả định

- Áp dụng cho cả hai nguồn nội dung markdown: khối `markdownFile` (nội dung file `.md`, nguồn D-05) và câu trả lời AI tự sinh markdown không qua file (nguồn V-04) — đúng theo mô tả hạng mục ("file `.md` kết quả, dù từ D-05 hay AI tự sinh — V-04"). Khối "Nội dung đã lấy từ `<url>`" (crawl URL, K-06) không đổi, vẫn hiện đầy đủ trực tiếp trong bong bóng như hiện tại (không thuộc hạng mục này).
- File chip tái dùng đúng hình thức hiển thị của `sora-file-chip` đã có trong Component Library (tên + icon), không cần thiết kế UI mới.
- Panel bên phải dùng chung dùng lại đúng khung `<aside>` đã có cho "Chỉ số nổi bật" (cùng vị trí, cùng kiểu đóng/mở), chỉ đổi nội dung bên trong theo loại panel đang mở.

## Ngoài phạm vi

- Không đổi khối "Nội dung đã lấy từ `<url>`" (K-06, crawl URL).
- Không thêm khả năng mở nhiều panel cùng lúc (side-by-side).
- Không đổi cách tạo/tải file `.md` đã có (D-05/V-04).
