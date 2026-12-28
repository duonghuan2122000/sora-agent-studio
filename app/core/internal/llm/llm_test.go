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
	if reply != "chào bạn" {
		t.Fatalf("unexpected reply: %q", reply)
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
