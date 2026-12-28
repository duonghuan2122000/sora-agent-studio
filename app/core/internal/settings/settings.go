// Package settings quản lý bảng key/value app_settings dùng chung cho các cài
// đặt đơn giản như system_prompt, user_prompt_default.
package settings

import (
	"database/sql"
	"fmt"
)

// Repository bọc *sql.DB để thao tác bảng app_settings.
type Repository struct {
	db *sql.DB
}

// New tạo Repository từ db đã mở và migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Get trả về giá trị của key. Nếu key chưa tồn tại, trả về chuỗi rỗng và err == nil
// (giá trị mặc định do migration seed sẵn cho các key đã biết như system_prompt).
func (r *Repository) Get(key string) (string, error) {
	var value string
	err := r.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("đọc setting %q: %w", key, err)
	}
	return value, nil
}

// Save tạo mới hoặc ghi đè giá trị của key.
func (r *Repository) Save(key, value string) error {
	_, err := r.db.Exec(`
		INSERT INTO app_settings (key, value, updated_at)
		VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, key, value)
	if err != nil {
		return fmt.Errorf("lưu setting %q: %w", key, err)
	}
	return nil
}
