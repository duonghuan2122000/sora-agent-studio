// Package database mở kết nối SQLite và chạy migration runner tự viết:
// đọc các file .sql versioned trong app/core/database/migrations (dạng
// <số thứ tự>_<tên>.sql), áp dụng tuần tự theo số thứ tự, ghi lại vào
// bảng schema_migrations để không áp dụng lại.
package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"

	"sora-agent-studio/core/database/migrations"
)

// Open mở (hoặc tạo) file SQLite tại path và trả về *sql.DB.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("mở database: %w", err)
	}
	return db, nil
}

type migrationFile struct {
	version int
	name    string
	sqlText string
}

// loadMigrations đọc toàn bộ file .sql trong fsys, sắp xếp theo version tăng dần.
func loadMigrations(fsys fs.FS) ([]migrationFile, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("đọc thư mục migration: %w", err)
	}

	result := make([]migrationFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}

		parts := strings.SplitN(strings.TrimSuffix(e.Name(), ".sql"), "_", 2)
		version, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("tên file migration %q không đúng định dạng <số>_<tên>.sql: %w", e.Name(), err)
		}

		name := e.Name()
		if len(parts) > 1 {
			name = parts[1]
		}

		content, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, fmt.Errorf("đọc file migration %q: %w", e.Name(), err)
		}

		result = append(result, migrationFile{version: version, name: name, sqlText: string(content)})
	}

	sort.Slice(result, func(i, j int) bool { return result[i].version < result[j].version })
	return result, nil
}

// Migrate áp dụng tuần tự các migration chưa chạy (theo thứ tự version tăng
// dần) lên db, dùng bảng schema_migrations để theo dõi migration đã áp dụng.
// Mỗi migration chạy trong một transaction riêng.
func Migrate(db *sql.DB) error {
	return migrateFS(db, migrations.FS)
}

func migrateFS(db *sql.DB, fsys fs.FS) error {
	files, err := loadMigrations(fsys)
	if err != nil {
		return err
	}

	// Migration 0001 tạo bảng schema_migrations; nếu đã tồn tại thì bỏ qua lỗi
	// "no such table" khi truy vấn applied bên dưới bằng cách tạo trước.
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`); err != nil {
		return fmt.Errorf("đảm bảo bảng schema_migrations: %w", err)
	}

	applied := map[int]bool{}
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("đọc schema_migrations: %w", err)
	}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan version: %w", err)
		}
		applied[v] = true
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("đóng rows schema_migrations: %w", err)
	}

	for _, f := range files {
		if applied[f.version] {
			continue
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("mở transaction cho migration %d: %w", f.version, err)
		}

		if _, err := tx.Exec(f.sqlText); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("chạy migration %d_%s: %w", f.version, f.name, err)
		}

		if _, err := tx.Exec(
			`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`,
			f.version, f.name,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("ghi schema_migrations cho migration %d: %w", f.version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", f.version, err)
		}
	}

	return nil
}
