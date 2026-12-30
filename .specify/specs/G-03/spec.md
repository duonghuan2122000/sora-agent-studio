# Đặc tả tính năng: Soát lại layout CaiDatView khớp Settings.dc.html

**Mã PBI**: G-03
**Hạng mục lộ trình**: G-03
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau khi `G-01`/`G-02` đổi bố cục sidebar chung (`AppShell.vue`), soát lại màn Cài đặt (`CaiDatView.vue`) so với prototype `prototype/Settings.dc.html`: layout 1 cột nội dung, `max-width`/padding, khối "Kết nối đã lưu" đúng dạng card viền nhấn cho kết nối mặc định, và sửa các điểm lệch phát hiện khi đối chiếu thực tế (khung nội dung không cuộn được khi màn hình thấp — tràn nội dung bị khung cha `overflow: hidden` của `AppShell` cắt mất, không có cách cuộn xem nốt phần bị che, kể cả nút "Lưu kết nối"/"Lưu thay đổi" ở cuối form).

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng mở màn Cài đặt trên một cửa sổ có chiều cao vừa/thấp (nội dung form dài hơn chiều cao khả dụng),
When họ cuộn xuống trong vùng nội dung Cài đặt,
Then toàn bộ nội dung (gồm cả nút hành động ở cuối form) cuộn được và xem được đầy đủ, không bị cắt mất bởi khung cha.

### Kịch bản chấp nhận

1. Mở màn Cài đặt (tab "Model & Provider") trên khung hiển thị thấp hơn chiều cao nội dung → cuộn được trong vùng nội dung Cài đặt để thấy hết toàn bộ form "Thêm kết nối mới" kể cả nút "Lưu kết nối"; sidebar chung bên trái và tiêu đề "Cài đặt" không bị cuộn theo (vẫn đúng hành vi cuộn riêng từng vùng như `HoiDapView`, R-10).
2. Chuyển sang tab "Prompt & Instruction" trên cùng điều kiện → cuộn được để thấy nút "Lưu thay đổi" ở cuối.
3. So khớp bằng mắt bố cục tổng thể (1 cột nội dung, `max-width`, padding, khối "Kết nối đã lưu" dạng card viền nhấn cho kết nối mặc định — không phải bảng) với `prototype/Settings.dc.html` trên khung hiển thị đủ cao (không cần cuộn) — không có khoảng trắng lệch bất thường do thay đổi layout sidebar ở `G-01`/`G-02`.

### Trường hợp biên

- Danh sách "Kết nối đã lưu" dài (nhiều kết nối) → vẫn cuộn được cùng cơ chế, không tạo thêm vùng cuộn lồng nhau không cần thiết.
- Không có kết nối nào ("Chưa có kết nối nào.") → layout không vỡ, không có khoảng trống bất thường.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cho phép cuộn toàn bộ nội dung màn Cài đặt (cả 2 tab) khi nội dung cao hơn vùng hiển thị, theo đúng cơ chế cuộn riêng từng vùng đã áp dụng ở `HoiDapView`/`AppShell` (R-10): khung cha khoá `height`/`overflow: hidden`, vùng nội dung con có `min-height: 0` + `overflow: auto`.
- **FR-002**: Hệ thống PHẢI giữ nguyên bố cục 1 cột nội dung, `max-width: 900px`, padding `36px 44px` đã khớp `prototype/Settings.dc.html`.
- **FR-003**: Hệ thống PHẢI giữ nguyên khối "Kết nối đã lưu" ở dạng card viền nhấn cho kết nối mặc định (không đổi sang bảng) — đã đúng theo prototype, không cần sửa.
- **FR-004**: Hệ thống KHÔNG được thay đổi logic form/kết nối (`useConnections`, `usePromptSettings`), chỉ sửa CSS layout.

## Tiêu chí thành công

- **SC-001**: Trên khung hiển thị thấp, cuộn trong vùng nội dung Cài đặt thấy được toàn bộ form (kể cả nút hành động cuối form) ở cả 2 tab.
- **SC-002**: So khớp bằng mắt bố cục tổng thể khớp `prototype/Settings.dc.html` trên khung hiển thị đủ cao.
- **SC-003**: Bộ test tự động (`vitest run`) qua, có test xác nhận quy ước CSS cuộn riêng (theo cùng kiểu test đã có cho `HoiDapView`/`AppShell` ở R-10).

## Giả định

- Nguyên nhân lệch: `.sora-view--cai-dat` (gốc `CaiDatView.vue`) chỉ có `display:flex; flex-direction:column; padding; max-width`, không khoá `min-height:0`/`overflow:auto`, trong khi khung cha `.sora-app-shell__content` (`AppShell.vue`) đã có `overflow:hidden` — khi nội dung cao hơn vùng hiển thị, phần vượt quá bị cắt mất thay vì cuộn được. Đây là lỗi tồn tại từ trước (không phải do `G-01`/`G-02` gây ra trực tiếp, nhưng cùng loại lỗi layout cần soát theo yêu cầu hạng mục này).
- Sửa bằng CSS thuần, tái dùng đúng quy ước đã ghi trong wiki (`kien-truc-ky-thuat`/`man-hinh-hoi-dap-cai-dat`, mục R-10): container cha cuộn riêng cần `min-height: 0` + `overflow-y: auto` (hoặc `overflow: auto`) trên `.sora-view--cai-dat`.

## Ngoài phạm vi

- Không sửa logic `useConnections`/`usePromptSettings`.
- Không sửa sidebar chung `AppShell.vue` (đã xử lý ở `G-01`/`G-02`).
- Không đổi khối "Kết nối đã lưu" sang dạng bảng — giữ nguyên dạng card đã đúng prototype.
