package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"sora-agent-studio/core/internal/connections"
	"sora-agent-studio/core/internal/crypto"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/internal/history"
	"sora-agent-studio/core/internal/llm"
	"sora-agent-studio/core/internal/settings"
	"sora-agent-studio/core/pkg/types"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}

	key, err := crypto.LoadOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
	if err != nil {
		t.Fatalf("tạo master key test: %v", err)
	}
	cipher, err := crypto.NewCipher(key)
	if err != nil {
		t.Fatalf("tạo cipher test: %v", err)
	}

	return &App{
		db:          db,
		connections: connections.New(db, cipher),
		history:     history.New(db),
		settings:    settings.New(db),
	}
}

func TestSendMessageSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"chào bạn"}}]}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	reply, err := a.SendMessage(0, "xin chào")
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	msg := reply.Message
	if msg.Role != "assistant" || msg.Content != "chào bạn" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if reply.ContextUsage.Used <= 0 || reply.ContextUsage.Total <= 0 {
		t.Fatalf("expected ContextUsage dương, got %+v", reply.ContextUsage)
	}

	detail, err := a.history.GetConversation(msg.ConversationID)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 2 || detail.Messages[0].Role != "user" || detail.Messages[0].Content != "xin chào" {
		t.Fatalf("unexpected messages đã lưu: %+v", detail.Messages)
	}
}

func TestSendMessageContextUsageAccumulates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"câu trả lời dài hơn chút để tăng token"}}]}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	first, err := a.SendMessage(0, "câu hỏi đầu tiên")
	if err != nil {
		t.Fatalf("send message 1: %v", err)
	}

	second, err := a.SendMessage(first.Message.ConversationID, "câu hỏi thứ hai")
	if err != nil {
		t.Fatalf("send message 2: %v", err)
	}

	if second.ContextUsage.Used <= first.ContextUsage.Used {
		t.Fatalf("expected used cộng dồn tăng: lượt 1=%d, lượt 2=%d", first.ContextUsage.Used, second.ContextUsage.Used)
	}
}

func TestSendMessageInsertsSystemPrompt(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"chào bạn"}}]}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", "Bạn là trợ lý hữu ích."); err != nil {
		t.Fatalf("save system_prompt: %v", err)
	}

	if _, err := a.SendMessage(0, "xin chào"); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	if len(messages) == 0 {
		t.Fatalf("expected messages gửi tới llm.Chat, got %+v", gotBody)
	}
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" || first["content"] != "Bạn là trợ lý hữu ích." {
		t.Fatalf("expected message đầu tiên là system prompt, got %+v", first)
	}
}

func TestSendMessageEmptySystemPromptNotInserted(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"chào bạn"}}]}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", ""); err != nil {
		t.Fatalf("save system_prompt rỗng: %v", err)
	}

	if _, err := a.SendMessage(0, "xin chào"); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	for _, m := range messages {
		mm, _ := m.(map[string]any)
		if mm["role"] == "system" {
			t.Fatalf("không được có message system khi system_prompt rỗng, got %+v", messages)
		}
	}
}

func TestSendMessageTrimsHistoryOverTokenBudget(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"chào bạn"}}]}`))
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, DefaultModelID: "gpt-4o", IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := a.settings.Save("system_prompt", "Bạn là trợ lý hữu ích."); err != nil {
		t.Fatalf("save system_prompt: %v", err)
	}

	// Tạo conversation với lịch sử cũ vượt xa defaultHistoryTokenBudget (mỗi message ~2000
	// ký tự ~ 500 token ước lượng, nhiều message cộng dồn vượt ngưỡng 4096).
	oldContent := make([]byte, 2000)
	for i := range oldContent {
		oldContent[i] = 'a'
	}
	conv, err := a.history.CreateConversation("hội thoại dài")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := a.history.SaveMessage(conv.ID, "user", string(oldContent)); err != nil {
			t.Fatalf("save old message %d: %v", i, err)
		}
	}

	if _, err := a.SendMessage(conv.ID, "câu hỏi mới nhất"); err != nil {
		t.Fatalf("send message: %v", err)
	}

	messages, _ := gotBody["messages"].([]any)
	if len(messages) == 0 {
		t.Fatalf("expected messages gửi tới llm.Chat, got %+v", gotBody)
	}
	first, _ := messages[0].(map[string]any)
	if first["role"] != "system" || first["content"] != "Bạn là trợ lý hữu ích." {
		t.Fatalf("expected message đầu tiên là system prompt, got %+v", first)
	}
	last, _ := messages[len(messages)-1].(map[string]any)
	if last["content"] != "câu hỏi mới nhất" {
		t.Fatalf("expected message cuối cùng là câu hỏi mới nhất, got %+v", last)
	}
	// 10 message cũ (2000 ký tự ~ 500 token) + system + câu hỏi mới phải bị cắt bớt phần
	// cũ: tổng số message gửi đi phải ít hơn 10 message cũ + system + câu hỏi mới (12).
	if len(messages) >= 12 {
		t.Fatalf("expected lịch sử cũ bị cắt bớt, got %d messages", len(messages))
	}
}

func TestTrimHistoryToTokenBudgetKeepsLatestAndOrder(t *testing.T) {
	history := []llm.ChatMessage{
		{Role: "user", Content: "aaaaaaaaaa"},   // ~2 token
		{Role: "assistant", Content: "bbbbbbbbbb"}, // ~2 token
		{Role: "user", Content: "cccccccccc"},   // ~2 token
	}
	trimmed := trimHistoryToTokenBudget(history, 3)
	if len(trimmed) == 0 || trimmed[len(trimmed)-1].Content != "cccccccccc" {
		t.Fatalf("expected message cuối cùng luôn còn lại, got %+v", trimmed)
	}
	if len(trimmed) >= len(history) {
		t.Fatalf("expected history bị cắt bớt khi vượt budget, got %d messages", len(trimmed))
	}
}

func TestSendMessageNoDefaultConnection(t *testing.T) {
	a := newTestApp(t)

	_, err := a.SendMessage(0, "xin chào")
	if err != connections.ErrNoDefault {
		t.Fatalf("expected ErrNoDefault, got %v", err)
	}

	list, err := a.history.ListConversations()
	if err != nil {
		t.Fatalf("list conversations: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("câu hỏi của người dùng phải vẫn được lưu lại, got %d conversation", len(list))
	}
}

func TestSendMessageModelError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	a := newTestApp(t)
	if _, err := a.connections.Save(types.ModelConnection{
		Name: "Mặc định", BaseURL: srv.URL, IsDefault: true,
	}); err != nil {
		t.Fatalf("save connection: %v", err)
	}

	_, err := a.SendMessage(0, "xin chào")
	if err == nil {
		t.Fatal("expected error khi model trả lỗi")
	}

	detail, err := a.history.GetConversation(1)
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	if len(detail.Messages) != 1 || detail.Messages[0].Role != "user" {
		t.Fatalf("message lỗi không được lưu, chỉ còn message user: %+v", detail.Messages)
	}
}
