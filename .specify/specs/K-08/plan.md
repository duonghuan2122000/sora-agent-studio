# Kế hoạch: K-08 — Báo lỗi rõ ràng khi crawl trang không đủ nội dung (SPA)

## File thêm/sửa

- `app/core/app.go`: `crawlURL` (var func bọc `Fetch`+`ExtractMarkdown`) thêm kiểm tra `len(md) < ngưỡng` sau khi trích xong → trả lỗi rõ ràng thay vì `(title, md, nil)`. Đặt ở đây (không phải trong `internal/webcrawl`) vì đây là chỗ đã quyết định "crawl thành công hay không" cho toàn luồng (K-05), lỗi tự động không được `GetOrCrawl` cache (đã đúng hành vi từ K-04) và tự động được `buildURLContextMessages` hiển thị cho người dùng (đã đúng hành vi từ K-05) — không cần sửa thêm gì ở 2 chỗ đó.
- `app/core/app_test.go`: thêm test cho `crawlURL` với HTML mẫu dạng SPA rỗng và HTML bài viết bình thường.

## Quyết định kỹ thuật

- Ngưỡng cố định `minCrawledContentLen = 200` ký tự (hằng số, không cấu hình) — đủ để loại khung SPA rỗng (`<div id="root"></div>` trích ra 0 ký tự) mà không ảnh hưởng bài viết thật (luôn dài hơn nhiều).
- Không sửa `internal/webcrawl.ExtractMarkdown` — vẫn trả `(title, md, nil)` như cũ, chỉ không trích được gì khi input gần rỗng (đúng thiết kế hiện có, test `TestExtractMarkdown_RongKhongCrash` đã xác nhận không crash).

## Rủi ro

- Không có.
