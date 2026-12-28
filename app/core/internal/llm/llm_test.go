package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"sora-agent-studio/core/pkg/types"
)

func TestChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-xxx" {
			t.Fatalf("thiếu header Authorization đúng: %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"chào bạn"}}]}`))
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL, APIKey: "sk-xxx", DefaultModelID: "gpt-4o"}
	reply, err := Chat(conn, []ChatMessage{{Role: "user", Content: "chào"}})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if reply.Content != "chào bạn" {
		t.Fatalf("unexpected reply: %q", reply.Content)
	}
}

func TestChatUsageFromResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"total_tokens":42}}`))
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL}
	reply, err := Chat(conn, []ChatMessage{{Role: "user", Content: "chào"}})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if reply.UsageTokens != 42 {
		t.Fatalf("expected UsageTokens=42, got %d", reply.UsageTokens)
	}
}

func TestChatNoUsageInResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL}
	reply, err := Chat(conn, []ChatMessage{{Role: "user", Content: "chào"}})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if reply.UsageTokens != 0 {
		t.Fatalf("expected UsageTokens=0 khi response không có usage, got %d", reply.UsageTokens)
	}
}

func TestEstimateTokens(t *testing.T) {
	if got := EstimateTokens(""); got != 0 {
		t.Fatalf("expected 0 cho chuỗi rỗng, got %d", got)
	}
	if got := EstimateTokens("abcd"); got != 1 {
		t.Fatalf("expected 1 cho 4 ký tự, got %d", got)
	}
	if got := EstimateTokens("abcde"); got != 2 {
		t.Fatalf("expected 2 cho 5 ký tự, got %d", got)
	}
}

func TestChatHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL}
	_, err := Chat(conn, []ChatMessage{{Role: "user", Content: "x"}})
	if err == nil {
		t.Fatal("expected error khi server trả 500")
	}
}

func TestChatInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("không phải json"))
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL}
	_, err := Chat(conn, []ChatMessage{{Role: "user", Content: "x"}})
	if err == nil {
		t.Fatal("expected error khi JSON hỏng")
	}
}

func TestChatEmptyBaseURL(t *testing.T) {
	_, err := Chat(types.ModelConnection{}, []ChatMessage{{Role: "user", Content: "x"}})
	if err == nil {
		t.Fatal("expected error khi Base URL rỗng")
	}
}

func TestChatStreamSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		lines := []string{
			`data: {"choices":[{"delta":{"content":"chào"}}]}`,
			`data: {"choices":[{"delta":{"content":" bạn"}}]}`,
			`data: {"choices":[{"delta":{}}],"usage":{"total_tokens":7}}`,
			`data: [DONE]`,
		}
		for _, l := range lines {
			_, _ = w.Write([]byte(l + "\n\n"))
		}
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL, DefaultModelID: "gpt-4o"}
	var deltas []string
	reply, err := ChatStream(conn, []ChatMessage{{Role: "user", Content: "chào"}}, func(delta string) {
		deltas = append(deltas, delta)
	})
	if err != nil {
		t.Fatalf("chatstream: %v", err)
	}
	if reply.Content != "chào bạn" {
		t.Fatalf("unexpected content: %q", reply.Content)
	}
	if reply.UsageTokens != 7 {
		t.Fatalf("unexpected usage: %d", reply.UsageTokens)
	}
	if len(deltas) != 2 || deltas[0] != "chào" || deltas[1] != " bạn" {
		t.Fatalf("unexpected deltas: %#v", deltas)
	}
}

func TestChatStreamInvalidChunkJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("data: không phải json\n\n"))
	}))
	defer srv.Close()

	conn := types.ModelConnection{BaseURL: srv.URL}
	_, err := ChatStream(conn, []ChatMessage{{Role: "user", Content: "x"}}, nil)
	if err == nil {
		t.Fatal("expected error khi chunk JSON hỏng")
	}
}

func TestChatStreamEmptyBaseURL(t *testing.T) {
	_, err := ChatStream(types.ModelConnection{}, []ChatMessage{{Role: "user", Content: "x"}}, nil)
	if err == nil {
		t.Fatal("expected error khi Base URL rỗng")
	}
}
