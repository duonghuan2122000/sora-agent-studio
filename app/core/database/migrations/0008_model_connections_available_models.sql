-- 0008_model_connections_available_models.sql
-- R-06: lưu lại danh sách model đã tải qua "Tải danh sách model" (S-05) để hiển thị
-- lại khi rời/mở lại trang Cài đặt, thay vì chỉ lưu default_model_id như trước.
-- QUYẾT ĐỊNH: thêm 1 cột JSON (phương án đơn giản nhất) thay vì bảng con, vì dữ liệu
-- chỉ là danh sách phẳng {id, displayName} gắn 1-1 với kết nối, không cần truy vấn riêng.
ALTER TABLE model_connections
    ADD COLUMN available_models TEXT NOT NULL DEFAULT '[]';
