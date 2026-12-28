# Đặc tả tính năng: Panel "Chỉ số nổi bật" ẩn/hiện

**Mã PBI**: M-04
**Hạng mục lộ trình**: M-04
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Panel bên phải view Hỏi đáp hiển thị "Chỉ số nổi bật" (dữ liệu mock), ẩn/hiện qua nút toggle ở header và qua link "Xem chỉ số nổi bật →" trong câu trả lời của AI. Mặc định ẩn. State cục bộ của view (composable `ref`, không cần cài Pinia vì project chưa có dependency này — dùng composable là đủ đáp ứng yêu cầu "state cục bộ").

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng bấm nút "Chỉ số nổi bật" ở header → panel bên phải hiện ra với dữ liệu mock; bấm lại (hoặc bấm nút đóng trong panel) → panel ẩn đi.

### Kịch bản chấp nhận
1. Mặc định tải trang → panel ẩn, nút toggle ở trạng thái "tắt".
2. Bấm nút toggle ở header → panel hiện, nút chuyển trạng thái "bật" (nhấn mạnh màu accent).
3. Bấm nút đóng (X) trong panel → panel ẩn, nút toggle về trạng thái "tắt".
4. Bấm link "Xem chỉ số nổi bật →" trong một bong bóng trả lời của AI → panel hiện (dù đang ẩn).

### Trường hợp biên
- Bấm toggle nhiều lần liên tiếp → chỉ đổi qua lại đúng 2 trạng thái, không lỗi.

## Yêu cầu chức năng

- **FR-001**: View PHẢI có state `insightVisible` (boolean, mặc định `false`) quản lý qua composable cục bộ.
- **FR-002**: Nút "Chỉ số nổi bật" ở header PHẢI toggle `insightVisible` khi bấm, và đổi style khi đang bật.
- **FR-003**: Panel bên phải CHỈ render khi `insightVisible === true`, gồm: tiêu đề + nút đóng, nhãn "AI tự động tạo" + nút "Phân tích lại" (chưa có hành vi thật, để A-06 nối sau), card số liệu mock, card biểu đồ cột mock, card nguồn dữ liệu mock.
- **FR-004**: Nút đóng (X) trong panel PHẢI đặt `insightVisible = false`.
- **FR-005**: Link "Xem chỉ số nổi bật →" trong bong bóng trả lời của AI PHẢI đặt `insightVisible = true` khi bấm.

## Tiêu chí thành công

- **SC-001**: Test toggle: bấm nút header → panel chuyển ẩn→hiện→ẩn đúng theo số lần bấm.
- **SC-002**: Test link trong câu trả lời → panel chuyển sang hiện.
- **SC-003**: Mặc định panel không render (ẩn) khi mount.

## Giả định

- Dữ liệu trong panel là mock cứng (giống dữ liệu mock hiện có trong `HoiDapView.vue`), chưa nối BE thật (nối ở A-06).
- Nút "Phân tích lại" chỉ hiện UI, không cần xử lý click (A-06 sẽ nối).

## Ngoài phạm vi

- Dữ liệu chỉ số thật từ LLM (A-06).
- Lưu trạng thái ẩn/hiện giữa các phiên/làm mới trang.
