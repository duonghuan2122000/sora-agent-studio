package database

import (
	"database/sql"
	"path/filepath"
	"testing"
	"testing/fstest"

	_ "modernc.org/sqlite"
)

func openMemDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("db.Close: %v", err)
		}
	})
	return db
}

func TestMigrate_AppliesInOrderAndRecordsVersions(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_second.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE b (id INTEGER PRIMARY KEY);`)},
		"0001_init.sql":   &fstest.MapFile{Data: []byte(`CREATE TABLE a (id INTEGER PRIMARY KEY);`)},
	}

	db := openMemDB(t)
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("migrateFS: %v", err)
	}

	for _, table := range []string{"a", "b", "schema_migrations"} {
		var name string
		if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name); err != nil {
			t.Fatalf("bảng %q chưa được tạo: %v", table, err)
		}
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("đếm schema_migrations: %v", err)
	}
	if count != 2 {
		t.Fatalf("muốn 2 migration được ghi nhận, nhận %d", count)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	fsys := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE a (id INTEGER PRIMARY KEY);`)},
	}

	db := openMemDB(t)
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("lần chạy đầu: %v", err)
	}
	// Chạy lại không được áp dụng lại migration 0001 (sẽ lỗi "table a already exists" nếu chạy lại).
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("lần chạy thứ hai (phải bỏ qua migration đã áp dụng): %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("đếm schema_migrations: %v", err)
	}
	if count != 1 {
		t.Fatalf("muốn 1 migration được ghi nhận sau 2 lần chạy, nhận %d", count)
	}
}

func TestMigrate_RealMigrationsDirApplies(t *testing.T) {
	db := openMemDB(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate (thư mục migration thật): %v", err)
	}

	var name string
	if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='schema_migrations'`).Scan(&name); err != nil {
		t.Fatalf("bảng schema_migrations chưa được tạo từ 0001_init.sql: %v", err)
	}
}
