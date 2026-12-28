# Spec: Thẻ lỗi hội thoại (ChatErrorCard)

**Mã PBI**: M-05
**Hạng mục lộ trình**: M-05

## Mô tả

Khi một lượt hỏi đáp thất bại, khung chat cần hiển thị một thẻ lỗi rõ ràng thay cho câu trả lời, với 2 biến thể: lỗi mạng và lỗi không xác định, kèm nút "Thử lại".

## Kịch bản & luồng người dùng

1. Người dùng gửi câu hỏi, yêu cầu thất bại do mất kết nối mạng → thẻ lỗi mạng hiện thay vị trí câu trả lời, với tiêu đề, mô tả, và nút "Thử lại".
2. Người dùng gửi câu hỏi, yêu cầu thất bại vì lý do khác (không phải mạng) → thẻ lỗi không xác định hiện, có thêm liên kết "Xem chi tiết lỗi".
3. Người dùng bấm nút "Thử lại" trên thẻ lỗi (bất kỳ loại nào) → component phát ra sự kiện cho nơi gọi biết để gửi lại yêu cầu trước đó (bản thân component không tự gọi lại API).

## Yêu cầu chức năng

- FR-1: Component nhận prop xác định loại lỗi (mạng / không xác định) và hiển thị đúng tiêu đề + mô tả + icon tương ứng loại đó.
- FR-2: Component hiển thị nút "Thử lại"; khi bấm, phát sự kiện `retry` để component cha xử lý.
- FR-3: Giao diện của 2 biến thể khớp đúng 2 card lỗi trong `prototype/Main.dc.html` (nền đỏ nhạt, viền đỏ nhạt, icon và chữ màu danger).
- FR-4: Biến thể lỗi không xác định có thêm liên kết phụ "Xem chi tiết lỗi" (không bắt buộc xử lý hành vi thật ở hạng mục này, chỉ cần có trong giao diện).

## Tiêu chí thành công

- Test tự động xác nhận: bấm nút "Thử lại" phát đúng sự kiện `retry`.
- Giao diện 2 biến thể lỗi khớp đúng 2 card lỗi trong prototype (nội dung, icon, bố cục).

## Giả định

- Nội dung text hiển thị lấy đúng theo prototype (`Lỗi kết nối mạng`, `Đã xảy ra lỗi không xác định`...); mã lỗi cụ thể (ví dụ `ERR_AGENT_0x7F`) truyền qua prop tuỳ chọn, mặc định dùng giá trị ví dụ trong prototype nếu không truyền.
- Component chỉ hiển thị UI và phát sự kiện; việc gọi lại API thật thuộc hạng mục `X-02` (nối state lỗi thật), ngoài phạm vi M-05.
- Dữ liệu hiển thị là tĩnh/mock, chưa nối với luồng chat thật (M-08).

## Ngoài phạm vi

- Gọi lại yêu cầu thật khi bấm "Thử lại" (thuộc X-02).
- Xử lý hành vi "Xem chi tiết lỗi" (mở modal/log chi tiết) — chỉ cần phần tử giao diện.
