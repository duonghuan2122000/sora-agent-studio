# spec.md

**Mã PBI**: D-04
**Hạng mục lộ trình**: D-04

## Mô tả
Cache kết quả convert: migration bảng `file_conversions` (file_id, md_content,
converted_at); IPC `GetOrConvert(fileId)` — trả cache nếu có, convert mới nếu chưa.

- Phạm vi: BE. Ước lượng: 3 giờ. Phụ thuộc: D-01, D-02, D-03, F-05 (đều ✅).
- Tiêu chí xong: Unit test — convert lần đầu ghi cache, lần hai đọc cache không
  convert lại (đếm số lần gọi converter).

Không có điểm cần làm rõ — dùng chế độ gọn (plan + tasks viết chung một lượt).
