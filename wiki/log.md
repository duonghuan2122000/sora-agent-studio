# Log — Wiki Sora Agent Studio

## [2026-12-27] bootstrap | Tạo wiki từ docs/ của repo

Bootstrap wiki tại `wiki/` (repo `duonghuan2122000/sora-agent-studio`). Ingest 3 nguồn từ `docs/`: `nghiep-vu.md`, `cong-nghe.md`, `lo-trinh.md` (copy nguyên vào `raw/`). Tạo 5 page: `nghiep-vu-cot-loi`, `kien-truc-ky-thuat`, `moi-truong-thi-cong`, `prototype-ui`, `lo-trinh-va-lan`; `index.md` làm mục lục; `CLAUDE.md` làm schema (khi nào re-ingest, loại page nào tạo/không tạo).

Ghi chú phát hiện khi ingest: sơ đồ cây thư mục trong `docs/cong-nghe.md` mục 2 vẫn còn sót tên thư mục cũ `be/`/`fe/` (đáng lẽ đã đổi thành `core/`/`ui/` ở lần đổi tên trước) — đã sửa trực tiếp trong `docs/cong-nghe.md` trước khi ingest, để wiki không kế thừa thông tin sai.

Trạng thái dự án tại thời điểm này: giai đoạn tài liệu/kế hoạch, chưa có hạng mục nào trong `lo-trinh.md` được đánh dấu `🚧`/`✅`, chưa có code trong `app/core`/`app/ui`.
