# Sora Agent Studio

Ứng dụng desktop (Windows/macOS/Linux) đóng vai trò trợ lý AI cho công việc văn phòng, với 4 nhóm năng lực cốt lõi:

1. Hỏi đáp thông tin cơ bản (chat với LLM, lưu lịch sử)
2. Đọc file PDF/Word/Excel
3. Chuyển đổi PDF/Word/Excel sang Markdown
4. Phân tích thông tin dựa trên tài liệu

## Trạng thái

Toàn bộ lộ trình gốc (`N`...`X`) và làn phản hồi vòng 2 (`R-01`…`R-15`, phát sinh từ phản hồi người dùng khi chạy thử app thật) đã hoàn tất. Xem tiến độ thi công chi tiết ở [`docs/lo-trinh.md`](docs/lo-trinh.md).

## Kiến trúc dự kiến

Wails (Go + Vue), tách Core/UI qua IPC:

```
app/
├── core/   # Go (Wails backend) — business logic, đọc/convert file, gọi LLM, SQLite
└── ui/     # Vue (Wails frontend) — hiển thị, tương tác
```

Chi tiết quy ước kỹ thuật: [`wiki/pages/kien-truc-ky-thuat.md`](wiki/pages/kien-truc-ky-thuat.md).

## Tài liệu

- Bắt đầu từ [`wiki/index.md`](wiki/index.md) để tra cứu kiến thức dự án (nghiệp vụ, kiến trúc, môi trường thi công, UI prototype, lộ trình).
- Nguồn sự thật gốc: [`docs/nghiep-vu.md`](docs/nghiep-vu.md), [`docs/cong-nghe.md`](docs/cong-nghe.md), [`docs/lo-trinh.md`](docs/lo-trinh.md).
- Hướng dẫn cho Claude Code: [`CLAUDE.md`](CLAUDE.md).
- Cách publish một phiên bản mới lên GitHub Releases: [`docs/release.md`](docs/release.md).

## Build/lint/test (một khi có code)

Môi trường cloud chỉ có Linux, không GUI thật — xem [`wiki/pages/moi-truong-thi-cong.md`](wiki/pages/moi-truong-thi-cong.md).

```bash
golangci-lint run    # Go lint
go test ./...          # Go unit test
eslint .                # Vue/TS lint
vue-tsc --noEmit        # Vue/TS type check
vitest run              # Vue/TS unit test
```

```bash
wails build
xvfb-run wails dev
```

Build/kiểm thử cho Windows/macOS cần máy thật (hạng mục `X-03` trong `docs/lo-trinh.md`).

## License

[MIT](LICENSE)
