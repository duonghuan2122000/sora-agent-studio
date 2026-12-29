# Test case — H-02: Tiêu đề khung chat theo hội thoại đang mở

## T002 — `HoiDapView.spec.ts`

- `renders file panel, header and chat + input bar` (cập nhật): phiên mới chưa mở hội thoại nào → tiêu đề mặc định `"Phiên hỏi đáp mới"` (không còn chữ cứng). PASS
- `R-15: AppShell báo mở 1 hội thoại...` (cập nhật): mở hội thoại id 2 → tiêu đề đổi đúng thành `"So sánh 2 bảng Excel chi phí"`. PASS
- `gửi câu hỏi đầu tiên trong phiên mới → sau khi hội thoại được tạo, tiêu đề khung chat đổi theo title vừa sinh (H-02)`: mount (tiêu đề mặc định) → gửi câu hỏi đầu → `loadHistory` chạy lại với title mới từ BE → tiêu đề đổi đúng. PASS
- Toàn bộ 41 test trong file đều PASS — không hồi quy các test khác.

## T003 — Build & test tổng hợp

```
npx vue-tsc --noEmit (app/ui) — pass
npx vitest run (app/ui) — 29 file, 157 test, tất cả PASS
```
