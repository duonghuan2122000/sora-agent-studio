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

	detail, err := repo.GetConversation(conv.ID, 0, 0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.Conversation.ID != conv.ID || len(detail.Messages) != 0 {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestGetConversationNotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.GetConversation(999, 0, 0)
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

	detail, err := repo.GetConversation(conv.ID, 0, 0)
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

// PG-01: >20 message → trang đầu (limit=20, beforeMessageID=0) chỉ trả về đúng 20 message
// gần nhất, HasMore=true; trang tiếp theo (beforeMessageID = id cũ nhất đã có) trả về tối đa
// 20 message cũ hơn kế tiếp, đúng thứ tự tăng dần.
func TestGetConversationPaginated(t *testing.T) {
	repo := newTestRepo(t)

	conv, err := repo.CreateConversation("A")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var ids []int64
	for i := 0; i < 25; i++ {
		m, err := repo.SaveMessage(conv.ID, "user", "msg")
		if err != nil {
			t.Fatalf("save message %d: %v", i, err)
		}
		ids = append(ids, m.ID)
	}

	page1, err := repo.GetConversation(conv.ID, 0, 20)
	if err != nil {
		t.Fatalf("get page1: %v", err)
	}
	if len(page1.Messages) != 20 || !page1.HasMore {
		t.Fatalf("expected 20 messages + HasMore=true, got %d messages, HasMore=%v", len(page1.Messages), page1.HasMore)
	}
	for i, m := range page1.Messages {
		if m.ID != ids[5+i] {
			t.Fatalf("expected page1[%d].ID=%d, got %d", i, ids[5+i], m.ID)
		}
	}

	page2, err := repo.GetConversation(conv.ID, page1.Messages[0].ID, 20)
	if err != nil {
		t.Fatalf("get page2: %v", err)
	}
	if len(page2.Messages) != 5 || page2.HasMore {
		t.Fatalf("expected 5 messages + HasMore=false, got %d messages, HasMore=%v", len(page2.Messages), page2.HasMore)
	}
	for i, m := range page2.Messages {
		if m.ID != ids[i] {
			t.Fatalf("expected page2[%d].ID=%d, got %d", i, ids[i], m.ID)
		}
	}

	page3, err := repo.GetConversation(conv.ID, page2.Messages[0].ID, 20)
	if err != nil {
		t.Fatalf("get page3: %v", err)
	}
	if len(page3.Messages) != 0 || page3.HasMore {
		t.Fatalf("expected 0 messages + HasMore=false khi hết tin cũ hơn, got %d, HasMore=%v", len(page3.Messages), page3.HasMore)
	}
}

// PG-01: hội thoại ≤ 20 message → trả đủ toàn bộ, HasMore=false.
func TestGetConversationPaginatedUnderLimit(t *testing.T) {
	repo := newTestRepo(t)

	conv, err := repo.CreateConversation("A")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := repo.SaveMessage(conv.ID, "user", "msg"); err != nil {
			t.Fatalf("save message %d: %v", i, err)
		}
	}

	detail, err := repo.GetConversation(conv.ID, 0, 20)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(detail.Messages) != 5 || detail.HasMore {
		t.Fatalf("expected 5 messages + HasMore=false, got %d, HasMore=%v", len(detail.Messages), detail.HasMore)
	}
}
