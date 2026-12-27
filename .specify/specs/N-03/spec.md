# Spec N-03

**Mã PBI**: N-03
**Hạng mục lộ trình**: N-03

Hạng mục lộ trình N-03: File hợp đồng event khung: `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts` (rỗng, chỉ có 1 hằng số ví dụ + convention comment)

- Phạm vi: BE+FE, chỉ đúng 2 file hợp đồng event, không thêm logic khác.
- Giờ: 1
- Phụ thuộc: N-01 (chưa ✅/🚧 trong `docs/lo-trinh.md` tại thời điểm làm — xem quyết định tự chọn bên dưới).
- Tiêu chí xong: Hai file tồn tại; Go build + `vue-tsc --noEmit` qua; README ngắn trong file giải thích quy ước thêm hằng số mới.

## Quyết định tự chọn (do phụ thuộc N-01 chưa xong)

N-01 (khởi tạo dự án Wails) chưa được đánh dấu `🚧`/`✅` trong `docs/lo-trinh.md`, `app/core` và `app/ui` chỉ có `.gitkeep`. Vì N-03 chỉ cần Go build qua và `vue-tsc --noEmit` qua cho đúng 2 file hợp đồng, quyết định: tạo **go.mod tối thiểu** trong `app/core` và **package.json + tsconfig.json tối thiểu** trong `app/ui` chỉ đủ để biên dịch/kiểm tra kiểu cho các file này — không làm thay công việc `wails init` đầy đủ của N-01 (không thêm Wails deps, main.go, Vite/Vue project thật). Khi N-01 chạy `wails init`, các file module tối thiểu này sẽ được N-01 thay thế/hợp nhất bình thường.

## Không trong phạm vi

- Không khởi tạo Wails project đầy đủ (N-01).
- Không thêm hằng số event nghiệp vụ thật (sẽ thêm khi các hạng mục dùng tới).
