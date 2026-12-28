// Package files quản lý metadata file đã nạp vào phiên làm việc (bảng files)
// và chọn loại parser phù hợp theo đuôi file (F-05).
package files

import (
	"database/sql"
	"fmt"
	"strings"

	"sora-agent-studio/core/pkg/types"
)

// Repository bọc *sql.DB để thao tác bảng files.
type Repository struct {
	db *sql.DB
}

// New tạo Repository từ db đã mở và migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// SelectParserType trả về loại parser ("excel", "docx", "pdf") tương ứng với đuôi file,
// không phân biệt hoa/thường. Trả lỗi nếu đuôi file không thuộc danh sách hỗ trợ.
func SelectParserType(path string) (string, error) {
	ext := strings.ToLower(path)
	switch {
	case strings.HasSuffix(ext, ".xlsx"), strings.HasSuffix(ext, ".csv"):
		return "excel", nil
	case strings.HasSuffix(ext, ".docx"):
		return "docx", nil
	case strings.HasSuffix(ext, ".pdf"):
		return "pdf", nil
	default:
		return "", fmt.Errorf("định dạng file không được hỗ trợ: %q", path)
	}
}

// Create ghi một bản ghi metadata file mới vào bảng files, trả về bản ghi đã lưu.
func (r *Repository) Create(path, name, fileType string) (types.FileRecord, error) {
	res, err := r.db.Exec(`
		INSERT INTO files (path, name, file_type) VALUES (?, ?, ?)
	`, path, name, fileType)
	if err != nil {
		return types.FileRecord{}, fmt.Errorf("ghi metadata file: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return types.FileRecord{}, fmt.Errorf("lấy id file vừa tạo: %w", err)
	}
	return r.get(id)
}

func (r *Repository) get(id int64) (types.FileRecord, error) {
	var f types.FileRecord
	err := r.db.QueryRow(`
		SELECT id, path, name, file_type, created_at FROM files WHERE id = ?
	`, id).Scan(&f.ID, &f.Path, &f.Name, &f.FileType, &f.CreatedAt)
	if err != nil {
		return types.FileRecord{}, fmt.Errorf("đọc file id=%d: %w", id, err)
	}
	return f, nil
}
