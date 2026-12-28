package history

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

func TestCreateAndListConversations(t *testing.T) {
	repo := newTestRepo(t)

	conv, err := repo.CreateConversation("Chào hỏi")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if conv.ID == 0 {
		t.Fatalf("expected ID được gán, got 0")
	}

	list, err := repo.ListConversations()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].Title != "Chào hỏi" {
		t.Fatalf("unexpected list: %+v", list)
	}
}

func TestGetConversationByID(t *testing.T) {
	repo := newTestRepo(t)

	conv, err := repo.CreateConversation("A")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	detail, err := repo.GetConversation(conv.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.Conversation.ID != conv.ID || len(detail.Messages) != 0 {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestGetConversationNotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.GetConversation(999)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSaveMessageAppendsAndOrders(t *testing.T) {
	repo := newTestRepo(t)

	conv, err := repo.CreateConversation("A")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	m1, err := repo.SaveMessage(conv.ID, "user", "xin chào")
	if err != nil {
		t.Fatalf("save message 1: %v", err)
	}
	if m1.ID == 0 || m1.ConversationID != conv.ID {
		t.Fatalf("unexpected message: %+v", m1)
	}

	m2, err := repo.SaveMessage(conv.ID, "assistant", "chào bạn")
	if err != nil {
		t.Fatalf("save message 2: %v", err)
	}

	detail, err := repo.GetConversation(conv.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(detail.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(detail.Messages))
	}
	if detail.Messages[0].ID != m1.ID || detail.Messages[1].ID != m2.ID {
		t.Fatalf("unexpected message order: %+v", detail.Messages)
	}
}

func TestSaveMessageNotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.SaveMessage(999, "user", "x")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
