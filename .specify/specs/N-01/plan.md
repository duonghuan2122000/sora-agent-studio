# Kế hoạch triển khai: Khung dự án Wails (Go + Vue)

**Mã PBI**: N-01
**Liên kết spec**: .specify/specs/N-01/spec.md
**Ngày tạo**: 2026-12-27

## Ngữ cảnh kỹ thuật

- Ngôn ngữ / Runtime: Go 1.27 (đã có), Node 22 + npm (đã có), Wails CLI v2.17.4 (đã cài qua `go install`)
- Framework: Wails v2, template `vue-ts` (Vue 3 + Vite + TypeScript strict)
- Lưu trữ dữ liệu: không có ở hạng mục này
- Kiểm thử: không có test nghiệp vụ; kiểm tra bằng build + chạy thử `xvfb-run`
- Nền tảng: Linux (môi trường thi công); Windows/macOS không kiểm chứng
- Ràng buộc: cấu trúc thư mục theo `docs/cong-nghe.md` mục 2 (`app/core`, `app/ui`)

## Kiểm tra theo hiến pháp dự án

Không có `.specify/memory/constitution.md`. Đối chiếu với `CLAUDE.md`: không đặt code ngoài `app/`, không thêm UI library, giữ `.gitkeep` không cần thiết thì xoá.

## Giai đoạn 0 — Kết quả nghiên cứu

Không có điểm `NEEDS CLARIFICATION`; không tạo `research.md`.

Quyết định chính:
- **Khởi tạo bằng `wails init -t vue-ts` trong thư mục tạm**, sau đó chuyển file vào `app/`. Lý do: `wails init` không cho chọn thư mục đích theo cấu trúc hai nhánh có sẵn.
- **Wails project nằm ở `app/core`** (có `wails.json`, `go.mod`, `main.go`), `frontend:dir` trỏ tới `../ui`. Lý do: Wails build chạy từ thư mục chứa `wails.json`, nên Go main package phải nằm ở đó; đặt frontend ngang hàng giữ đúng cấu trúc đã chốt.
- Go module tên `sora-agent-studio/core` hoặc tương đương, khai báo trong `app/core/go.mod`.

## Giai đoạn 1 — Thiết kế

- Mô hình dữ liệu: không áp dụng.
- Hợp đồng giao diện: không áp dụng (hợp đồng event/type thuộc N-03, N-04).
- Kịch bản khởi động nhanh: chạy `cd app/core && wails build` rồi `xvfb-run wails dev`.

## Cấu trúc dự án dự kiến

```
app/
├── core/                 # wails.json, go.mod, main.go, app.go (từ template)
│   ├── internal/         # giữ trống, có .gitkeep
│   └── pkg/              # giữ trống, có .gitkeep
└── ui/                   # frontend Vue+Vite+TS từ template (package.json, vite.config.ts, src/...)
    └── src/
        ├── components/   # .gitkeep
        ├── views/        # .gitkeep
        ├── styles/       # .gitkeep
        └── shared/       # .gitkeep
```

Xoá `app/core/.gitkeep` và `app/ui/.gitkeep` khi đã có file thật. Thêm `.gitignore` cho `app/ui/node_modules` và `app/core/build/bin` nếu template chưa có ở cấp repo (`.gitignore` gốc đã có `node_modules/`, `dist/`, `/bin/`).

## Rủi ro & ngoại lệ có lý do

- `wails` có thể tải nhiều module Go lần đầu; đã kiểm tra GOPROXY và cài được.
- Template có thể sinh `wails.json` với `frontend:dir` mặc định; phải sửa đúng sang `../ui`.
- `wails dev` cần webview thật; dùng `xvfb-run`, nếu thất bại vì thiếu thư viện GTK/WebKit thì ghi vào bằng chứng và thử cài gói hệ thống qua apt trước khi báo lỗi.
- Không kiểm chứng Windows/macOS (ghi rõ trong bằng chứng).
