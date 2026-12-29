package llm

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// setLogDirForTest mở SetLogDir(dir) và tự đóng logFile khi test xong — tránh file còn mở
// khiến t.TempDir() không xoá được thư mục tạm trên Windows.
func setLogDirForTest(t *testing.T, dir string) {
	t.Helper()
	if err := SetLogDir(dir); err != nil {
		t.Fatalf("SetLogDir: %v", err)
	}
	t.Cleanup(func() {
		logMu.Lock()
		defer logMu.Unlock()
		if logFile != nil {
			_ = logFile.Close()
			logFile = nil
		}
	})
}

func readLogLines(t *testing.T, dir string) []exchangeLogEntry {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "llm.log"))
	if err != nil {
		t.Fatalf("open llm.log: %v", err)
	}
	defer f.Close()

	var entries []exchangeLogEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e exchangeLogEntry
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			t.Fatalf("parse dòng log: %v (dòng: %s)", err, scanner.Text())
		}
		entries = append(entries, e)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan llm.log: %v", err)
	}
	return entries
}

func TestLogExchangeGhiDungField(t *testing.T) {
	dir := t.TempDir()
	setLogDirForTest(t, dir)

	logExchange("http://localhost:1234/v1", "gpt-4o",
		[]ChatMessage{{Role: "user", Content: "xin chào"}}, "chào bạn", 42, nil)

	entries := readLogLines(t, dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 dòng log, got %d", len(entries))
	}
	e := entries[0]
	if e.BaseURL != "http://localhost:1234/v1" || e.Model != "gpt-4o" {
		t.Fatalf("sai baseURL/model, got %+v", e)
	}
	if len(e.Messages) != 1 || e.Messages[0].Content != "xin chào" {
		t.Fatalf("sai messages, got %+v", e.Messages)
	}
	if e.Content != "chào bạn" || e.UsageTokens != 42 {
		t.Fatalf("sai content/usageTokens, got %+v", e)
	}
	if e.Error != "" {
		t.Fatalf("expected không có error, got %q", e.Error)
	}
}

func TestLogExchangeGhiLoi(t *testing.T) {
	dir := t.TempDir()
	setLogDirForTest(t, dir)

	logExchange("http://x", "m1", []ChatMessage{{Role: "user", Content: "hỏi"}}, "", 0, os.ErrDeadlineExceeded)

	entries := readLogLines(t, dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 dòng log, got %d", len(entries))
	}
	if entries[0].Error == "" {
		t.Fatalf("expected có field error khi callErr != nil, got %+v", entries[0])
	}
	if entries[0].Content != "" {
		t.Fatalf("expected content rỗng khi lỗi, got %q", entries[0].Content)
	}
}

func TestLogExchangeNhieuLanGhiNhieuDongRieng(t *testing.T) {
	dir := t.TempDir()
	setLogDirForTest(t, dir)

	logExchange("http://x", "m1", []ChatMessage{{Role: "user", Content: "câu 1"}}, "trả lời 1", 1, nil)
	logExchange("http://x", "m1", []ChatMessage{{Role: "user", Content: "câu 2"}}, "trả lời 2", 2, nil)

	entries := readLogLines(t, dir)
	if len(entries) != 2 {
		t.Fatalf("expected 2 dòng log riêng biệt, got %d", len(entries))
	}
	if entries[0].Content != "trả lời 1" || entries[1].Content != "trả lời 2" {
		t.Fatalf("sai thứ tự/nội dung các dòng, got %+v", entries)
	}
}
