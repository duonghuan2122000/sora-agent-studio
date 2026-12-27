package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"sora-agent-studio/core/internal/database"
)

// App struct
type App struct {
	ctx context.Context
	db  *sql.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	dbPath, err := appDBPath()
	if err != nil {
		println("Error (db path):", err.Error())
		return
	}

	db, err := database.Open(dbPath)
	if err != nil {
		println("Error (open db):", err.Error())
		return
	}

	if err := database.Migrate(db); err != nil {
		println("Error (migrate db):", err.Error())
		return
	}

	a.db = db
}

// appDBPath trả về đường dẫn file SQLite trong thư mục config của người dùng
// (ví dụ ~/.config/sora-agent-studio/app.db trên Linux).
func appDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("xác định thư mục config: %w", err)
	}

	appDir := filepath.Join(dir, "sora-agent-studio")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", fmt.Errorf("tạo thư mục %q: %w", appDir, err)
	}

	return filepath.Join(appDir, "app.db"), nil
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
