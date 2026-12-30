// Package history quản lý lưu & tải lịch sử hội thoại: tạo/liệt kê conversations
// và thêm/đọc messages của một conversation (bảng conversations, messages).
package history

import (
	"database/sql"
	"errors"
	"fmt"

	"sora-agent-studio/core/pkg/types"
)

// ErrNotFound trả về khi thao tác trên một conversation id không tồn tại.
var ErrNotFound = errors.New("không tìm thấy hội thoại")

// Repository bọc *sql.DB để thao tác CRUD bảng conversations, messages.
type Repository struct {
	db *sql.DB
}

// New tạo Repository từ db đã mở và migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateConversation tạo một phiên hội thoại mới với title, trả về bản ghi đã lưu.
func (r *Repository) CreateConversation(title string) (types.Conversation, error) {
	res, err := r.db.Exec(`
		INSERT INTO conversations (title, updated_at) VALUES (?, datetime('now'))
	`, title)
	if err != nil {
		return types.Conversation{}, fmt.Errorf("tạo conversation: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return types.Conversation{}, fmt.Errorf("lấy id conversation vừa tạo: %w", err)
	}
	return r.getConversation(id)
}

// ListConversations trả về toàn bộ phiên hội thoại, mới cập nhật nhất trước.
func (r *Repository) ListConversations() ([]types.Conversation, error) {
	rows, err := r.db.Query(`
		SELECT id, title, created_at, updated_at FROM conversations ORDER BY updated_at DESC, id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("truy vấn conversations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	result := make([]types.Conversation, 0)
	for rows.Next() {
		var c types.Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan conversations: %w", err)
		}
		result = append(result, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("đọc conversations: %w", err)
	}
	return result, nil
}

// GetConversation trả về một conversation cùng message của nó (theo thời gian tăng dần).
// Trả về ErrNotFound nếu id không tồn tại.
//
// limit <= 0: không giới hạn, trả về toàn bộ message (hành vi cũ — dùng cho luồng nội bộ
// cần toàn bộ lịch sử, như build ngữ cảnh gửi model ở SendMessage, PG-01/FR-005).
// limit > 0: phân trang — trả về tối đa limit message gần nhất (hoặc gần nhất trước
// beforeMessageID nếu beforeMessageID > 0), kèm HasMore báo còn message cũ hơn hay không.
func (r *Repository) GetConversation(id int64, beforeMessageID int64, limit int) (types.ConversationDetail, error) {
	conv, err := r.getConversation(id)
	if err != nil {
		return types.ConversationDetail{}, err
	}

	var rows *sql.Rows
	switch {
	case limit <= 0:
		rows, err = r.db.Query(`
			SELECT id, conversation_id, role, content, created_at
			FROM messages WHERE conversation_id = ? ORDER BY id ASC
		`, id)
	case beforeMessageID > 0:
		rows, err = r.db.Query(`
			SELECT id, conversation_id, role, content, created_at
			FROM messages WHERE conversation_id = ? AND id < ? ORDER BY id DESC LIMIT ?
		`, id, beforeMessageID, limit+1)
	default:
		rows, err = r.db.Query(`
			SELECT id, conversation_id, role, content, created_at
			FROM messages WHERE conversation_id = ? ORDER BY id DESC LIMIT ?
		`, id, limit+1)
	}
	if err != nil {
		return types.ConversationDetail{}, fmt.Errorf("truy vấn messages: %w", err)
	}
	defer func() { _ = rows.Close() }()

	messages := make([]types.Message, 0)
	for rows.Next() {
		var m types.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return types.ConversationDetail{}, fmt.Errorf("scan messages: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return types.ConversationDetail{}, fmt.Errorf("đọc messages: %w", err)
	}

	hasMore := false
	if limit > 0 {
		hasMore = len(messages) > limit
		if hasMore {
			messages = messages[:limit]
		}
		for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
			messages[i], messages[j] = messages[j], messages[i]
		}
	}

	return types.ConversationDetail{Conversation: conv, Messages: messages, HasMore: hasMore}, nil
}

// SaveMessage thêm một message vào conversation, cập nhật updated_at của conversation,
// trả về message đã lưu (có ID). Trả về ErrNotFound nếu conversationId không tồn tại.
func (r *Repository) SaveMessage(conversationID int64, role, content string) (types.Message, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return types.Message{}, fmt.Errorf("mở transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		UPDATE conversations SET updated_at = datetime('now') WHERE id = ?
	`, conversationID)
	if err != nil {
		return types.Message{}, fmt.Errorf("cập nhật conversation %d: %w", conversationID, err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return types.Message{}, ErrNotFound
	}

	msgRes, err := tx.Exec(`
		INSERT INTO messages (conversation_id, role, content) VALUES (?, ?, ?)
	`, conversationID, role, content)
	if err != nil {
		return types.Message{}, fmt.Errorf("thêm message: %w", err)
	}
	id, err := msgRes.LastInsertId()
	if err != nil {
		return types.Message{}, fmt.Errorf("lấy id message vừa thêm: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return types.Message{}, fmt.Errorf("commit thêm message: %w", err)
	}

	var m types.Message
	if err := r.db.QueryRow(`
		SELECT id, conversation_id, role, content, created_at FROM messages WHERE id = ?
	`, id).Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
		return types.Message{}, fmt.Errorf("đọc lại message vừa thêm: %w", err)
	}

	return m, nil
}

func (r *Repository) getConversation(id int64) (types.Conversation, error) {
	var c types.Conversation
	err := r.db.QueryRow(`
		SELECT id, title, created_at, updated_at FROM conversations WHERE id = ?
	`, id).Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return types.Conversation{}, ErrNotFound
	}
	if err != nil {
		return types.Conversation{}, fmt.Errorf("truy vấn conversation %d: %w", id, err)
	}
	return c, nil
}
