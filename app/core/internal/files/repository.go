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

// GetByID trả về metadata file theo id.
func (r *Repository) GetByID(id int64) (types.FileRecord, error) {
	return r.get(id)
}

// GetOrConvert trả về markdown cache của file (file_conversions) nếu có; nếu chưa,
// gọi convert() để tạo markdown mới, ghi vào cache rồi trả về (D-04).
func (r *Repository) GetOrConvert(fileID int64, convert func() (string, error)) (string, error) {
	cached, ok, err := r.getConversion(fileID)
	if err != nil {
		return "", err
	}
	if ok {
		return cached, nil
	}

	md, err := convert()
	if err != nil {
		return "", err
	}

	if err := r.saveConversion(fileID, md); err != nil {
		return "", err
	}
	return md, nil
}

func (r *Repository) getConversion(fileID int64) (string, bool, error) {
	var md string
	err := r.db.QueryRow(`
		SELECT md_content FROM file_conversions WHERE file_id = ?
	`, fileID).Scan(&md)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("đọc cache convert file id=%d: %w", fileID, err)
	}
	return md, true, nil
}

func (r *Repository) saveConversion(fileID int64, md string) error {
	_, err := r.db.Exec(`
		INSERT INTO file_conversions (file_id, md_content) VALUES (?, ?)
	`, fileID, md)
	if err != nil {
		return fmt.Errorf("ghi cache convert file id=%d: %w", fileID, err)
	}
	return nil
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
