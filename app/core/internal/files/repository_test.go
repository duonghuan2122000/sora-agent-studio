package files

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sora-agent-studio/core/internal/database"
)

// writeTempFile tạo file tạm chứa content, trả về đường dẫn — dùng làm file
// nguồn giả lập cho UploadFile trong test (F-07).
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("tạo file tạm %q: %v", path, err)
	}
	return path
}

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}
	return New(db)
}

func TestSelectParserType(t *testing.T) {
	cases := []struct {
		path    string
		want    string
		wantErr bool
	}{
		{"bao-cao.xlsx", "excel", false},
		{"du-lieu.csv", "excel", false},
		{"ho-so.docx", "docx", false},
		{"tai-lieu.pdf", "pdf", false},
		{"BAO-CAO.XLSX", "excel", false},
		{"Tai-Lieu.PDF", "pdf", false},
		{"ghi-chu.txt", "", true},
		{"anh.png", "", true},
	}

	for _, c := range cases {
		got, err := SelectParserType(c.path)
		if c.wantErr {
			if err == nil {
				t.Errorf("SelectParserType(%q) = %q, muốn lỗi nhưng không có", c.path, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("SelectParserType(%q) lỗi không mong muốn: %v", c.path, err)
			continue
		}
		if got != c.want {
			t.Errorf("SelectParserType(%q) = %q, muốn %q", c.path, got, c.want)
		}
	}
}

func TestCreate(t *testing.T) {
	repo := newTestRepo(t)
	storageDir := t.TempDir()
	src := writeTempFile(t, "bao-cao.xlsx", "noi-dung")

	rec, err := repo.Create(src, "bao-cao.xlsx", "excel", storageDir)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if rec.ID == 0 {
		t.Fatalf("expected id != 0, got %d", rec.ID)
	}
	if rec.Name != "bao-cao.xlsx" || rec.FileType != "excel" {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if rec.CreatedAt == "" {
		t.Fatalf("expected createdAt được gán tự động")
	}

	// Cột path phải là đường dẫn bản sao dạng YYYY/MM/<file_id>.<ext>, không
	// phải đường dẫn gốc.
	wantSuffix := filepath.Join("files", nowFunc().Format("2006"), nowFunc().Format("01"), "1.xlsx")
	if rec.Path == src {
		t.Fatalf("expected path là bản sao, vẫn trỏ về đường dẫn gốc: %q", rec.Path)
	}
	if filepath.Base(filepath.Dir(rec.Path)) != nowFunc().Format("01") {
		t.Fatalf("expected path nằm trong thư mục con MM, got %q (muốn hậu tố %q)", rec.Path, wantSuffix)
	}

	var count int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM files WHERE id = ?`, rec.ID).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 row in files, got %d", count)
	}
}

// TestCreate_SourceFileDeleted kiểm tra xoá file gốc ngay sau khi UploadFile
// (Create) xong, đọc lại bản sao (rec.Path) vẫn thành công — tiêu chí chính
// của F-07.
func TestCreate_SourceFileDeleted(t *testing.T) {
	repo := newTestRepo(t)
	storageDir := t.TempDir()
	src := writeTempFile(t, "bao-cao.xlsx", "noi-dung-goc")

	rec, err := repo.Create(src, "bao-cao.xlsx", "excel", storageDir)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := os.Remove(src); err != nil {
		t.Fatalf("xoá file gốc: %v", err)
	}

	content, err := os.ReadFile(rec.Path)
	if err != nil {
		t.Fatalf("đọc lại bản sao sau khi xoá file gốc: %v", err)
	}
	if string(content) != "noi-dung-goc" {
		t.Fatalf("nội dung bản sao không khớp: %q", content)
	}
}

// TestCreate_SeparateMonthFolders kiểm tra upload 2 file ở 2 tháng khác nhau
// (giả lập thời gian qua nowFunc) nằm ở 2 thư mục con YYYY/MM khác nhau.
func TestCreate_SeparateMonthFolders(t *testing.T) {
	repo := newTestRepo(t)
	storageDir := t.TempDir()
	origNow := nowFunc
	defer func() { nowFunc = origNow }()

	nowFunc = func() time.Time { return time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC) }
	rec1, err := repo.Create(writeTempFile(t, "a.xlsx", "a"), "a.xlsx", "excel", storageDir)
	if err != nil {
		t.Fatalf("create rec1: %v", err)
	}

	nowFunc = func() time.Time { return time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC) }
	rec2, err := repo.Create(writeTempFile(t, "b.xlsx", "b"), "b.xlsx", "excel", storageDir)
	if err != nil {
		t.Fatalf("create rec2: %v", err)
	}

	dir1 := filepath.Dir(rec1.Path)
	dir2 := filepath.Dir(rec2.Path)
	if dir1 == dir2 {
		t.Fatalf("expected 2 thư mục con khác nhau, got cùng %q", dir1)
	}
	if filepath.Base(dir1) != "01" || filepath.Base(dir2) != "02" {
		t.Fatalf("expected thư mục con 01 và 02, got %q và %q", dir1, dir2)
	}
}

// TestDelete kiểm tra xoá bản ghi files cũng dọn luôn bản sao vật lý.
func TestDelete(t *testing.T) {
	repo := newTestRepo(t)
	storageDir := t.TempDir()
	rec, err := repo.Create(writeTempFile(t, "a.xlsx", "a"), "a.xlsx", "excel", storageDir)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := repo.Delete(rec.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := os.Stat(rec.Path); !os.IsNotExist(err) {
		t.Fatalf("expected bản sao đã bị xoá, got err=%v", err)
	}

	var count int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM files WHERE id = ?`, rec.ID).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected bản ghi files đã xoá, got count=%d", count)
	}
}

func TestGetOrConvert_CachesResult(t *testing.T) {
	repo := newTestRepo(t)
	src := writeTempFile(t, "bao-cao.xlsx", "noi-dung")
	rec, err := repo.Create(src, "bao-cao.xlsx", "excel", t.TempDir())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	calls := 0
	convert := func() (string, error) {
		calls++
		return "## sheet1\n\n| a |", nil
	}

	md1, err := repo.GetOrConvert(rec.ID, convert)
	if err != nil {
		t.Fatalf("GetOrConvert lần 1: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected converter gọi 1 lần, got %d", calls)
	}

	md2, err := repo.GetOrConvert(rec.ID, convert)
	if err != nil {
		t.Fatalf("GetOrConvert lần 2: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected converter KHÔNG gọi lại ở lần 2 (cache), got %d lần gọi", calls)
	}
	if md1 != md2 {
		t.Fatalf("expected cache trả cùng nội dung, got %q vs %q", md1, md2)
	}
}
