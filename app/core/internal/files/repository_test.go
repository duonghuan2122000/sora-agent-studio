package files

import (
	"database/sql"
	"testing"

	"sora-agent-studio/core/internal/database"
)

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

	rec, err := repo.Create("/tmp/bao-cao.xlsx", "bao-cao.xlsx", "excel")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if rec.ID == 0 {
		t.Fatalf("expected id != 0, got %d", rec.ID)
	}
	if rec.Path != "/tmp/bao-cao.xlsx" || rec.Name != "bao-cao.xlsx" || rec.FileType != "excel" {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if rec.CreatedAt == "" {
		t.Fatalf("expected createdAt được gán tự động")
	}

	var count int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM files WHERE id = ?`, rec.ID).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 row in files, got %d", count)
	}
}

func TestGetOrConvert_CachesResult(t *testing.T) {
	repo := newTestRepo(t)
	rec, err := repo.Create("/tmp/bao-cao.xlsx", "bao-cao.xlsx", "excel")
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
