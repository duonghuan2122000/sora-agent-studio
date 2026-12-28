# Wiki note — S-08: mã hoá api_key tại rest

Đã làm: mã hoá cột `api_key` trong `model_connections` bằng AES-256-GCM trước
khi ghi SQLite, giải mã khi `List()`. Master key 32 byte sinh ngẫu nhiên, lưu
`~/.config/sora-agent-studio/master.key` (0600), tách biệt file DB (0002 không
đổi schema, chỉ đổi nghĩa cột là ciphertext base64 với prefix `v1:`).

File code chính:
- `app/core/internal/crypto/crypto.go` — `LoadOrCreateMasterKey`, `Cipher.Encrypt/Decrypt`, `IsEncrypted`.
- `app/core/internal/connections/connections.go` — `Repository.cipher`, encrypt ở `Save`, decrypt ở `List`, `encryptLegacyPlaintextKeys()` chạy một lần trong `New()`.
- `app/core/app.go` — `appMasterKeyPath()`, tạo `crypto.Cipher` ở `startup`, truyền vào `connections.New(db, cipher)`.

Quyết định/quy tắc mới:
- Giá trị rỗng không mã hoá (tránh ciphertext thừa khi chưa đặt api_key).
- Giá trị không có prefix `v1:` được coi là plaintext cũ (từ S-02) — `Decrypt` trả nguyên văn, migration tự mã hoá lại khi `connections.New()` chạy lần đầu (không cần script/migration riêng).
- `TestConnection`/`ListRemoteModels` nhận `conn` đã giải mã từ form/List nên không đổi logic, chỉ test lại để xác nhận không hỏng (S-04/S-05).

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm `app/core/internal/crypto` vào kiến trúc Core, nguyên tắc mã hoá api_key tại rest); `wiki/pages/nghiep-vu-cot-loi.md` nếu có mục ràng buộc bảo mật kết nối model.

Bằng chứng test: `.specify/specs/S-08/evidence/go-test.log` (toàn bộ test `internal/crypto` và `internal/connections` PASS).
