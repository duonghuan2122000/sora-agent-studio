// Package llm gọi API chat completions (chuẩn OpenAI) của kết nối model đã cấu hình
// ở làn S để phục vụ Hỏi đáp tự do (M-08). Không streaming.
package llm

import (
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
}

// Chat gửi messages tới `{baseUrl}/chat/completions` của conn, trả về nội dung trả lời
// (choices[0].message.content). Dùng chung quy ước header xác thực với làn S
// (connections.buildModelsRequest): Authorization: Bearer, hoặc x-api-key.
func Chat(conn types.ModelConnection, messages []ChatMessage) (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	if baseURL == "" {
		return "", errors.New("base URL không được để trống")
	}

	items := make([]chatRequestItem, 0, len(messages))
	for _, m := range messages {
		items = append(items, chatRequestItem(m))
	}
	body, err := json.Marshal(chatRequest{Model: conn.DefaultModelID, Messages: items})
	if err != nil {
		return "", fmt.Errorf("dựng request chat: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("base URL không hợp lệ: %w", err)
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
			return "", fmt.Errorf("hết thời gian chờ kết nối tới %s", baseURL)
		}
		return "", fmt.Errorf("không kết nối được: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("server trả về lỗi %d", resp.StatusCode)
	}

	var parsed chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", fmt.Errorf("không đọc được response chat (JSON không hợp lệ): %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("model không trả về câu trả lời nào")
	}

	return parsed.Choices[0].Message.Content, nil
}
