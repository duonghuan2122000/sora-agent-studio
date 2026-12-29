// Package llm gọi API chat completions (chuẩn OpenAI) của kết nối model đã cấu hình
// ở làn S để phục vụ Hỏi đáp tự do (M-08). Chat không streaming (giữ cho nơi khác có thể
// cần); ChatStream (R-04) stream: true, gọi onChunk cho từng đoạn nhận được.
package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"sora-agent-studio/core/pkg/types"
)

const requestTimeout = 60 * time.Second

// ChatMessage là một lượt hỏi/đáp gửi tới model (role: "user" | "assistant" | "system").
type ChatMessage struct {
	Role    string
	Content string
}

type chatRequest struct {
	Model    string            `json:"model"`
	Messages []chatRequestItem `json:"messages"`
	Stream   bool              `json:"stream,omitempty"`
}

type chatRequestItem struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage *struct {
		TotalTokens int64 `json:"total_tokens"`
	} `json:"usage"`
}

// ChatResult là kết quả gọi Chat: nội dung trả lời kèm số token thật của lượt
// này nếu provider trả về trong response.usage.total_tokens (X-01). UsageTokens
// == 0 nghĩa là provider không trả usage — gọi EstimateTokens để ước lượng thay thế.
type ChatResult struct {
	Content     string
	UsageTokens int64
}

// EstimateTokens ước lượng số token của s khi API không trả usage thật, theo quy
// ước phổ biến ~4 ký tự/token (shortcut: không chính xác theo tokenizer của từng
// model, đủ dùng để hiển thị gần đúng; nâng cấp lên tokenizer riêng nếu cần số chính xác).
func EstimateTokens(s string) int64 {
	if len(s) == 0 {
		return 0
	}
	return int64((len(s) + 3) / 4)
}

// Chat gửi messages tới `{baseUrl}/chat/completions` của conn, trả về nội dung trả lời
// (choices[0].message.content). Dùng chung quy ước header xác thực với làn S
// (connections.buildModelsRequest): Authorization: Bearer, hoặc x-api-key.
func Chat(conn types.ModelConnection, messages []ChatMessage) (result ChatResult, err error) {
	// L-01: log lại request/response dù hàm trả về ở nhánh nào (named return + defer thay vì
	// sửa từng điểm return) — phục vụ debug khi model không tuân prompt/provider lỗi.
	defer func() {
		logExchange(conn.BaseURL, conn.DefaultModelID, messages, result.Content, result.UsageTokens, err)
	}()

	baseURL := strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	if baseURL == "" {
		return ChatResult{}, errors.New("base URL không được để trống")
	}

	items := make([]chatRequestItem, 0, len(messages))
	for _, m := range messages {
		items = append(items, chatRequestItem(m))
	}
	body, err := json.Marshal(chatRequest{Model: conn.DefaultModelID, Messages: items})
	if err != nil {
		return ChatResult{}, fmt.Errorf("dựng request chat: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ChatResult{}, fmt.Errorf("base URL không hợp lệ: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if conn.APIKey != "" {
		if conn.AuthHeader == "x-api-key" {
			req.Header.Set("x-api-key", conn.APIKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+conn.APIKey)
		}
	}

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
			return ChatResult{}, fmt.Errorf("hết thời gian chờ kết nối tới %s", baseURL)
		}
		return ChatResult{}, fmt.Errorf("không kết nối được: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResult{}, fmt.Errorf("server trả về lỗi %d", resp.StatusCode)
	}

	var parsed chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return ChatResult{}, fmt.Errorf("không đọc được response chat (JSON không hợp lệ): %w", err)
	}
	if len(parsed.Choices) == 0 {
		return ChatResult{}, errors.New("model không trả về câu trả lời nào")
	}

	content := parsed.Choices[0].Message.Content
	usageTokens := int64(0)
	if parsed.Usage != nil {
		usageTokens = parsed.Usage.TotalTokens
	}
	return ChatResult{Content: content, UsageTokens: usageTokens}, nil
}

// streamChunk là một dòng "data: {...}" của response SSE chuẩn OpenAI-compatible
// (stream: true).
type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *struct {
		TotalTokens int64 `json:"total_tokens"`
	} `json:"usage"`
}

// ChatStream như Chat nhưng gửi `stream: true` và gọi onChunk(delta) cho mỗi đoạn nội
// dung mới nhận được từ response Server-Sent Events (R-04), trước khi trả về ChatResult
// cuối cùng với Content là toàn bộ nội dung đã cộng dồn. onChunk không được gọi với
// chuỗi rỗng. Nếu onChunk == nil, hành vi đọc stream vẫn như cũ (không phát chunk).
func ChatStream(conn types.ModelConnection, messages []ChatMessage, onChunk func(delta string)) (result ChatResult, err error) {
	// L-01: như Chat — log request/response ở mọi nhánh return qua defer.
	defer func() {
		logExchange(conn.BaseURL, conn.DefaultModelID, messages, result.Content, result.UsageTokens, err)
	}()

	baseURL := strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	if baseURL == "" {
		return ChatResult{}, errors.New("base URL không được để trống")
	}

	items := make([]chatRequestItem, 0, len(messages))
	for _, m := range messages {
		items = append(items, chatRequestItem(m))
	}
	body, err := json.Marshal(chatRequest{Model: conn.DefaultModelID, Messages: items, Stream: true})
	if err != nil {
		return ChatResult{}, fmt.Errorf("dựng request chat: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ChatResult{}, fmt.Errorf("base URL không hợp lệ: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if conn.APIKey != "" {
		if conn.AuthHeader == "x-api-key" {
			req.Header.Set("x-api-key", conn.APIKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+conn.APIKey)
		}
	}

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
			return ChatResult{}, fmt.Errorf("hết thời gian chờ kết nối tới %s", baseURL)
		}
		return ChatResult{}, fmt.Errorf("không kết nối được: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResult{}, fmt.Errorf("server trả về lỗi %d", resp.StatusCode)
	}

	var contentBuilder strings.Builder
	usageTokens := int64(0)
	sawAnyChunk := false

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return ChatResult{}, fmt.Errorf("không đọc được chunk stream (JSON không hợp lệ): %w", err)
		}
		if chunk.Usage != nil {
			usageTokens = chunk.Usage.TotalTokens
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta.Content
		if delta == "" {
			continue
		}
		sawAnyChunk = true
		contentBuilder.WriteString(delta)
		if onChunk != nil {
			onChunk(delta)
		}
	}
	if err := scanner.Err(); err != nil {
		return ChatResult{}, fmt.Errorf("lỗi đọc response stream: %w", err)
	}
	if !sawAnyChunk {
		return ChatResult{}, errors.New("model không trả về câu trả lời nào")
	}

	return ChatResult{Content: contentBuilder.String(), UsageTokens: usageTokens}, nil
}
