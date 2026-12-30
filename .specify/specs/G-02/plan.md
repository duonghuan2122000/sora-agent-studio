# Kế hoạch triển khai: G-02

## File sẽ sửa

- `app/ui/src/components/AppShell.vue` — bọc khối "Lịch sử hội thoại" (tiêu đề mục `__section-label` + `__history`) trong `<template v-if="isHoiDap">`, tái dùng computed `isHoiDap` đã có từ `G-01`.
- `app/ui/src/components/AppShell.spec.ts` — sửa bài test "R-15: hiện danh sách lịch sử hội thoại ở menu chính kể cả khi đang ở màn Cài đặt" thành hành vi mới (ẩn ở Cài đặt); thêm test xác nhận hiện lại khi quay về Hỏi đáp.

## Quyết định kỹ thuật

- Không tạo computed mới — `isHoiDap` đã tồn tại trong `AppShell.vue` (thêm ở G-01 cho khối file), dùng lại nguyên cho khối lịch sử.
- Dùng `v-if` (ẩn hẳn khỏi DOM) chứ không `v-show`/CSS, đúng yêu cầu FR-002.
- Không đổi `useConversationHistory` — dữ liệu vẫn tải/giữ nguyên ở tầng composable, chỉ ẩn phần render.

## Rủi ro / lưu ý

- Bài test cũ ở `AppShell.spec.ts` khẳng định hành vi ngược lại (hiện ở Cài đặt) — phải sửa trực tiếp test đó theo hành vi mới, không phải lỗi hồi quy.
- Test "bấm 1 mục lịch sử từ màn Cài đặt → chuyển sang Hỏi đáp" (dòng ~95-108) hiện bấm vào `.sora-app-shell__history-item` trong khi đang ở `/cai-dat` — với thay đổi này khối đó không còn hiện ở Cài đặt nữa, nên kịch bản test đó không còn hợp lệ và cần bỏ/viết lại cho khớp hành vi mới (chỉ bấm được mục lịch sử khi đang ở Hỏi đáp).
