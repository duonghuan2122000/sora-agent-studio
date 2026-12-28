# Log — Wiki Sora Agent Studio

## [2026-12-27] bootstrap | Tạo wiki từ docs/ của repo

Bootstrap wiki tại `wiki/` (repo `duonghuan2122000/sora-agent-studio`). Ingest 3 nguồn từ `docs/`: `nghiep-vu.md`, `cong-nghe.md`, `lo-trinh.md` (copy nguyên vào `raw/`). Tạo 5 page: `nghiep-vu-cot-loi`, `kien-truc-ky-thuat`, `moi-truong-thi-cong`, `prototype-ui`, `lo-trinh-va-lan`; `index.md` làm mục lục; `CLAUDE.md` làm schema (khi nào re-ingest, loại page nào tạo/không tạo).

Ghi chú phát hiện khi ingest: sơ đồ cây thư mục trong `docs/cong-nghe.md` mục 2 vẫn còn sót tên thư mục cũ `be/`/`fe/` (đáng lẽ đã đổi thành `core/`/`ui/` ở lần đổi tên trước) — đã sửa trực tiếp trong `docs/cong-nghe.md` trước khi ingest, để wiki không kế thừa thông tin sai.

Trạng thái dự án tại thời điểm này: giai đoạn tài liệu/kế hoạch, chưa có hạng mục nào trong `lo-trinh.md` được đánh dấu `🚧`/`✅`, chưa có code trong `app/core`/`app/ui`.

## [2026-12-27] ingest | N-01 — Khung dự án Wails

Hạng mục N-01 hoàn tất: `app/core` (Go module `sora-agent-studio/core`, wails.json, main.go, app.go) và `app/ui` (Vue 3 + Vite + TS strict từ template vue-ts). Build Linux qua với `-tags webkit2_41`; `wails dev` dưới Xvfb thoát sạch với `WAILS_DEV_ALLOWED_HOSTS=wails.localhost`. Quyết định: Vite xuất vào `app/core/frontend/dist` vì `go:embed` không vượt thư mục cha. Cập nhật: `kien-truc-ky-thuat`, `moi-truong-thi-cong`, `lo-trinh-va-lan`; raw đồng bộ `lo-trinh.md`, `cong-nghe.md`.

## [2026-12-28] ingest | Đính chính thuật ngữ: method binding Wails thay cho "IPC"

Theo yêu cầu đối chiếu với tài liệu Wails tại wails.io/features/bindings/methods/ (phát hiện đây là tài liệu Wails v3 — khái niệm "Services", project đang dùng Wails v2.17.4). Kết luận: cơ chế giao tiếp Core↔UI hiện tại **không phải** một lớp IPC tự viết, mà là **method binding gốc của Wails v2** (bind trực tiếp trên struct `App`). Quyết định: giữ nguyên Wails v2, không nâng cấp v3 (đổi mô hình lớn, cần CLI `wails3` không có trong môi trường cloud) — chỉ đính chính thuật ngữ trong docs/wiki.

Cập nhật `docs/cong-nghe.md` mục 2 (tiêu đề + nội dung, có hộp ghi chú đính chính) và mục 6/7/8 (đổi "IPC" → "method binding" ở các chỗ mô tả cơ chế); `docs/lo-trinh.md` mục 1 (thêm ghi chú). Wiki: `kien-truc-ky-thuat.md` (sửa heading + thêm ghi chú đính chính, giải thích khác biệt với Services của Wails v3), `index.md` (mô tả lại mục kien-truc-ky-thuat). Raw đồng bộ `cong-nghe.md`, `lo-trinh.md`.
