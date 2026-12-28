// Package files quản lý metadata file đã nạp vào phiên làm việc (bảng files)
// và chọn loại parser phù hợp theo đuôi file (F-05).
package files

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sora-agent-studio/core/pkg/types"
)

// nowFunc trả về thời điểm hiện tại, tách riêng để unit test giả lập thời gian
// khác nhau giữa các lần upload (F-07).
var nowFunc = time.Now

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

// Create sao chép file ở srcPath vào thư mục lưu trữ riêng của app
// (storageDir/files/YYYY/MM/<file_id>.<ext>, theo thời điểm upload) rồi ghi bản
// ghi metadata trỏ tới bản sao đó — không giữ đường dẫn gốc, tránh mất nội dung
// nếu người dùng xoá/di chuyển file gốc sau khi upload (F-07).
func (r *Repository) Create(srcPath, name, fileType, storageDir string) (types.FileRecord, error) {
	res, err := r.db.Exec(`
		INSERT INTO files (path, name, file_type) VALUES (?, ?, ?)
	`, srcPath, name, fileType)
	if err != nil {
		return types.FileRecord{}, fmt.Errorf("ghi metadata file: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return types.FileRecord{}, fmt.Errorf("lấy id file vừa tạo: %w", err)
	}

	destPath := storagePath(storageDir, id, srcPath)
	if err := copyFile(srcPath, destPath); err != nil {
		return types.FileRecord{}, fmt.Errorf("sao chép file vào kho lưu trữ: %w", err)
	}

	if _, err := r.db.Exec(`UPDATE files SET path = ? WHERE id = ?`, destPath, id); err != nil {
		return types.FileRecord{}, fmt.Errorf("cập nhật đường dẫn bản sao: %w", err)
	}
	return r.get(id)
}

// Delete xoá bản ghi files theo id và dọn luôn bản sao vật lý tương ứng trong
// thư mục lưu trữ (F-07). Không lỗi nếu file vật lý đã không còn tồn tại.
func (r *Repository) Delete(id int64) error {
	rec, err := r.get(id)
	if err != nil {
		return err
	}
	if _, err := r.db.Exec(`DELETE FROM files WHERE id = ?`, id); err != nil {
		return fmt.Errorf("xoá bản ghi file id=%d: %w", id, err)
	}
	if err := os.Remove(rec.Path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("xoá bản sao %q: %w", rec.Path, err)
	}
	return nil
}

// storagePath tính đường dẫn bản sao storageDir/files/YYYY/MM/<id>.<ext>, chia
// thư mục con theo thời điểm upload hiện tại (nowFunc) để cho phép xoá theo lô
// cả thư mục tháng/năm sau này.
func storagePath(storageDir string, id int64, srcPath string) string {
	now := nowFunc()
	ext := filepath.Ext(srcPath)
	return filepath.Join(storageDir, "files", now.Format("2006"), now.Format("01"), fmt.Sprintf("%d%s", id, ext))
}

// copyFile sao chép nội dung src sang dst, tạo thư mục cha của dst nếu chưa có.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("mở file nguồn %q: %w", src, err)
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("tạo thư mục %q: %w", filepath.Dir(dst), err)
	}

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("tạo file đích %q: %w", dst, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("sao chép nội dung sang %q: %w", dst, err)
	}
	return nil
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
