# Đặc tả tính năng: Toggle xem preview/mã nguồn markdown

**Mã PBI**: V-03
**Hạng mục lộ trình**: V-03
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`V-02` hiển thị nội dung file đã chuyển đổi sang Markdown dạng đã render (preview). Một số người dùng muốn xem lại mã nguồn `.md` thô (ví dụ để copy chính xác). Cần thêm toggle "Xem preview / Xem mã nguồn" trên khối đó, mặc định hiện preview, bấm chuyển sang xem mã nguồn thô và ngược lại.

## Kịch bản & luồng người dùng

### Luồng chính
Khối markdown file (từ `V-02`) mặc định hiện bản đã render (preview). Có một toggle 2 lựa chọn "Preview"/"Mã nguồn". Bấm "Mã nguồn" → hiện text `.md` thô (giống hành vi `<pre>` trước `V-02`). Bấm lại "Preview" → quay về bản đã render.

### Kịch bản chấp nhận
1. Mở khối markdown file → mặc định hiện preview đã render (không cần bấm gì).
2. Bấm "Mã nguồn" → hiện đúng text `.md` thô, không còn render thành HTML.
3. Bấm lại "Preview" → quay về đúng bản đã render như ban đầu.
4. Nút "Tải file .md" vẫn hoạt động đúng như `V-02`, không phụ thuộc đang ở chế độ nào.

### Trường hợp biên
- Nhiều khối markdown file khác nhau trong cùng khung chat (nhiều lần hỏi "xem dạng markdown") → mỗi khối có trạng thái toggle độc lập, bấm toggle ở khối này không ảnh hưởng khối khác.

## Yêu cầu chức năng

- **FR-001**: Khối markdown file PHẢI có toggle 2 lựa chọn để chuyển giữa "Preview" (đã render) và "Mã nguồn" (text thô).
- **FR-002**: Mặc định PHẢI hiện "Preview".
- **FR-003**: Toggle PHẢI dùng lại pattern tabs sẵn có (`sora-tabs`), không tạo UI toggle riêng.
- **FR-004**: Trạng thái toggle của mỗi khối markdown file PHẢI độc lập với các khối khác trong cùng phiên chat.
- **FR-005**: Nút "Tải file .md" PHẢI giữ nguyên hành vi, không phụ thuộc chế độ xem hiện tại.

## Tiêu chí thành công

- **SC-001**: Mặc định hiện preview; bấm toggle chuyển đúng sang mã nguồn thô; bấm lại chuyển đúng về preview.
- **SC-002**: Hai khối markdown file khác nhau có trạng thái toggle độc lập.
- **SC-003**: `vitest run` qua, không phá test cũ.

## Giả định

- Trạng thái toggle chỉ tồn tại trong bộ nhớ runtime của view (không lưu bền), reset khi tải lại hội thoại — tương tự các state cục bộ khác của `HoiDapView.vue`.

## Ngoài phạm vi

- Lưu trạng thái toggle qua các lần mở lại hội thoại.
- Áp dụng toggle này cho câu trả lời AI thường (nhánh `role === 'assistant'`).
