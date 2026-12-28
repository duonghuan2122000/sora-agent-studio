package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"sora-agent-studio/core/internal/connections"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/internal/history"
	"sora-agent-studio/core/internal/settings"
	"sora-agent-studio/core/pkg/types"
)

// App struct
type App struct {
	ctx         context.Context
	db          *sql.DB
	connections *connections.Repository
	history     *history.Repository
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
	a.history = history.New(db)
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

// TestConnection gọi thử 1 request nhẹ tới Base URL của conn (form data hoặc bản ghi đã lưu),
// trả ok hoặc lỗi kèm thông điệp để FE hiển thị ngay dưới nút "Kiểm tra kết nối".
func (a *App) TestConnection(conn types.ModelConnection) types.ConnectionTestResult {
	return a.connections.TestConnection(conn)
}

// ListRemoteModels gọi GET {base_url}/models của conn (form data hoặc bản ghi đã lưu) và trả
// về danh sách model khả dụng để FE đổ vào bảng editable (S-05).
func (a *App) ListRemoteModels(conn types.ModelConnection) ([]types.RemoteModel, error) {
	return a.connections.ListRemoteModels(conn)
}

// ListConversations trả về toàn bộ phiên hội thoại đã lưu, mới nhất trước.
func (a *App) ListConversations() ([]types.Conversation, error) {
	return a.history.ListConversations()
}

// GetConversation trả về một phiên hội thoại cùng toàn bộ message của nó theo id.
func (a *App) GetConversation(id int64) (types.ConversationDetail, error) {
	return a.history.GetConversation(id)
}

// SaveMessage thêm một message vào phiên hội thoại conversationId. Nếu conversationId == 0,
// tạo mới một phiên hội thoại (title lấy từ content, cắt ngắn) rồi thêm message vào đó.
// Trả về message đã lưu (bao gồm conversationId thực tế).
func (a *App) SaveMessage(conversationID int64, role, content string) (types.Message, error) {
	if conversationID == 0 {
		title := content
		if len(title) > 80 {
			title = title[:80]
		}
		conv, err := a.history.CreateConversation(title)
		if err != nil {
			return types.Message{}, err
		}
		conversationID = conv.ID
	}
	return a.history.SaveMessage(conversationID, role, content)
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
