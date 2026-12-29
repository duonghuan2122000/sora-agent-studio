# Kế hoạch kỹ thuật: W-01 — Checklist migration Wails v2 → v3

**Mã PBI**: W-01 · **Chế độ**: gọn (1 làn, không sửa code)

## File sẽ tạo/sửa

- `.specify/specs/W-01/checklist-migration.md` (mới): checklist chính, mỗi mục có trạng thái `đã xác nhận` / `chưa xác nhận` + nguồn.
- `.specify/specs/W-01/wiki-note.md`: không cần (chạy đơn lẻ, không `--batch`).
- `docs/lo-trinh-v2.md`: giữ `🚧 W-01`; chỉ đổi `✅` khi checklist đầy đủ.

## Quyết định kỹ thuật chính

- Nguồn đối chiếu: (1) code hiện tại — `app/core/main.go` (`wails.Run(&options.App{...})`), `app/core/app.go` (các `runtime.*`); (2) migration guide v3 — chỉ dùng phần đọc được, ghi rõ nguồn.
- Không suy đoán API v3 từ trí nhớ: mục nào thiếu nguồn ghi `chưa xác nhận`.
- Điểm đã xác nhận từ web search (`v3.wails.io` search snippet): `application.New(application.Options{...})`, `Services` + `application.NewService(...)`, `app.Window.New()`, import `github.com/wailsapp/wails/v3/pkg/application`, v3.0.0 yêu cầu Go 1.26+.

## Rủi ro

- Trang migration guide trả 403 khi tải tự động → nhiều mục sẽ là `chưa xác nhận`. Hạng mục giữ `🚧`, cần người dùng dán nội dung guide hoặc cấp đường đọc khác.
- Kiểm tra bắt buộc không áp dụng vì không đổi code: chỉ xác nhận checklist tồn tại và có đủ mục.
