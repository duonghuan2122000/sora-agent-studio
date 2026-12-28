package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"sora-agent-studio/core/internal/connections"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/internal/settings"
	"sora-agent-studio/core/pkg/types"
)

// App struct
type App struct {
	ctx         context.Context
	db          *sql.DB
	connections *connections.Repository
	settings    *settings.Repository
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
	a.connections = connections.New(db)
	a.settings = settings.New(db)
}

// ListConnections trả về toàn bộ kết nối model đã lưu.
func (a *App) ListConnections() ([]types.ModelConnection, error) {
	return a.connections.List()
}

// SaveConnection tạo mới (conn.ID == 0) hoặc cập nhật kết nối model, trả về bản ghi đã lưu.
func (a *App) SaveConnection(conn types.ModelConnection) (types.ModelConnection, error) {
	return a.connections.Save(conn)
}

// DeleteConnection xoá một kết nối model theo id.
func (a *App) DeleteConnection(id int64) error {
	return a.connections.Delete(id)
}

// SetDefaultConnection đặt kết nối id làm mặc định duy nhất.
func (a *App) SetDefaultConnection(id int64) error {
	return a.connections.SetDefault(id)
}

// GetSetting trả về giá trị của một cài đặt theo key (vd "system_prompt", "user_prompt_default").
// Trả về chuỗi rỗng nếu key chưa tồn tại.
func (a *App) GetSetting(key string) (string, error) {
	return a.settings.Get(key)
}

// SaveSetting tạo mới hoặc ghi đè giá trị của một cài đặt theo key.
func (a *App) SaveSetting(key, value string) error {
	return a.settings.Save(key, value)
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
