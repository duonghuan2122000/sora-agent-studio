# Wiki schema — Sora Agent Studio (LLM-wiki)

Wiki này theo tư tưởng **LLM-wiki**: `raw/` là nguồn gốc bất biến (hiện là 3 file doc của repo), `pages/` là kiến thức do LLM biên soạn và duy trì, `index.md`/`log.md` là mục lục + nhật ký. Khi dùng skill `sora-wiki`, đọc file này trước để biết quy ước riêng của domain.

## Nguồn (raw)

- `raw/nghiep-vu.md` ← `docs/nghiep-vu.md` — mục tiêu nghiệp vụ, luồng xử lý, ràng buộc, ngoài phạm vi.
- `raw/cong-nghe.md` ← `docs/cong-nghe.md` — quyết định kỹ thuật, kiến trúc, quy ước code, môi trường build/test.
- `raw/lo-trinh.md` ← `docs/lo-trinh.md` — lộ trình thi công theo làn, trạng thái từng hạng mục (v1 — N/C/M/S/F/D/A/R/X).
- `raw/lo-trinh-v2.md` ← `docs/lo-trinh-v2.md` — lộ trình bổ sung (v2): làn `P` (Plugin), `W` (nâng cấp Wails v3), `U` (Update App), `V` (preview Markdown), `T` (tray & notification). Không sửa `lo-trinh.md`, chỉ thêm hạng mục mới; mã hạng mục của v2 không được trùng mã đã dùng ở v1 hay giữa các làn v2 với nhau.

Các file `docs/*.md` gốc trong repo là **nguồn sự thật chính thức**, có thể đổi theo thời gian (đặc biệt `lo-trinh.md` — trạng thái `✅`/`🚧` đổi liên tục khi thi công). Khi re-ingest, luôn **copy đè** bản mới nhất từ `docs/` vào `raw/` trước khi đọc, để tránh wiki lệch khỏi doc gốc.

## Loại page

- **Page nghiệp vụ**: một nhóm năng lực hoặc luồng nghiệp vụ (ví dụ "4 nhóm năng lực cốt lõi", "luồng xử lý file").
- **Page kỹ thuật**: một mảng quyết định kiến trúc/công nghệ (ví dụ "kiến trúc Core↔UI qua IPC", "quy ước dùng chung").
- **Page vận hành/lộ trình**: cách chia việc, làn, mốc, trạng thái thi công — đây là page **đổi thường xuyên nhất**, nên giữ ngắn và trỏ về `raw/lo-trinh.md` cho số liệu chi tiết (số giờ, phụ thuộc từng hạng mục) thay vì chép lại toàn bộ bảng.
- Không tạo page cho từng hạng mục `lo-trinh.md` riêng lẻ (quá nhỏ, đổi liên tục) — chỉ tổng hợp theo làn/mốc.

## Quy ước

- Frontmatter: `title`, `date` (ngày cập nhật gần nhất), `tags`, `sources` (danh sách file trong `raw/` liên quan).
- Liên kết chéo bằng `[[Tên Page]]` (không gắn `.md`, không gắn thư mục `pages/`).
- Khi `docs/lo-trinh.md` đổi trạng thái hạng mục (✅/🚧) nhưng không đổi cấu trúc làn/mốc → không cần ingest lại toàn bộ, chỉ cập nhật số liệu tiến độ trong `pages/lo-trinh-va-lan.md` nếu người dùng hỏi; việc tick checklist hàng ngày do `/sora-new-feature` tự làm trên `docs/lo-trinh.md`, không qua wiki.
- Khi `docs/cong-nghe.md`/`docs/nghiep-vu.md` đổi quyết định đã ghi trong page → sửa trực tiếp trong page, ghi chú rõ "cập nhật theo raw mới, thay thế quyết định cũ" trong `log.md`, không giữ song song 2 bản mâu thuẫn.
- Không cần Obsidian Dataview phức tạp — dự án nhỏ, ưu tiên page ngắn, dễ đọc hơn cấu trúc máy đọc.
