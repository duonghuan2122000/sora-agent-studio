package llm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// logMu bảo vệ ghi file logExchange khỏi nhiều goroutine gọi LLM đồng thời.
var logMu sync.Mutex
var logFile *os.File

// exchangeLogEntry là 1 dòng JSON ghi lại 1 lần gọi LLM (L-01), phục vụ debug — xem
// messages/model thật sự đã gửi và nội dung/lỗi nhận về mà không cần công cụ debug mạng riêng.
type exchangeLogEntry struct {
	Time        string        `json:"time"`
	BaseURL     string        `json:"baseUrl"`
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Content     string        `json:"content,omitempty"`
	UsageTokens int64         `json:"usageTokens,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// SetLogDir mở (tạo nếu chưa có) file log.log trong dir để logExchange ghi vào. Gọi 1 lần
// lúc app khởi động (ServiceStartup); không gọi thì logExchange là no-op, không lỗi.
func SetLogDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "llm.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	logMu.Lock()
	defer logMu.Unlock()
	if logFile != nil {
		_ = logFile.Close()
	}
	logFile = f
	return nil
}

// logExchange ghi 1 dòng JSON cho 1 lần gọi Chat/ChatStream — content/callErr tuỳ theo gọi
// thành công hay thất bại, không bao giờ cả hai cùng có giá trị thật sự (FR-001, FR-002).
func logExchange(baseURL, model string, messages []ChatMessage, content string, usageTokens int64, callErr error) {
	logMu.Lock()
	f := logFile
	logMu.Unlock()
	if f == nil {
		return
	}

	entry := exchangeLogEntry{
		Time:        time.Now().Format(time.RFC3339Nano),
		BaseURL:     baseURL,
		Model:       model,
		Messages:    messages,
		Content:     content,
		UsageTokens: usageTokens,
	}
	if callErr != nil {
		entry.Error = callErr.Error()
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}

	logMu.Lock()
	defer logMu.Unlock()
	_, _ = f.Write(append(line, '\n'))
}
