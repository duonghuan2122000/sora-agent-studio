package history

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Loại của một MessageBlock (V2-01) — một tin nhắn là danh sách các block, thay vì
// đoán ý định qua chỉ báo text trong content (cách làm cũ, V-06).
const (
	BlockTypeText = "text"
	BlockTypeFile = "file"
)

// MessageBlock là một phần nội dung của tin nhắn: đoạn text thường, hoặc file kết quả
// AI tự sinh (FileName chỉ có ý nghĩa khi Type == BlockTypeFile).
type MessageBlock struct {
	Type     string `json:"type"`
	Content  string `json:"content"`
	FileName string `json:"filename,omitempty"`
}

// legacyFileMarkerRe khớp chỉ báo file kết quả theo cách lưu cũ (V-06): dòng
// <!--sora-file:ten-file.md--> ở cuối content. internal/history không import được
// package main (app.go) nên khai lại regex này — chấp nhận trùng lặp nhỏ để đọc đúng
// dữ liệu cũ, thay vì tái cấu trúc app.go ngoài phạm vi V2-01.
var legacyFileMarkerRe = regexp.MustCompile(`(?s)\n*<!--sora-file:([^\n>]+)-->\s*$`)

// ParseMessageContent đọc content đã lưu trong DB, trả về danh sách block, đọc được cả 3
// dạng: JSON mảng block (mới), plain text cũ (1 block text), text có chỉ báo file cũ (2
// block: text + file). Dữ liệu không khớp dạng nào (kể cả JSON hỏng) → 1 block text
// nguyên văn, không bao giờ lỗi/mất dữ liệu (FR-004).
func ParseMessageContent(raw string) []MessageBlock {
	var blocks []MessageBlock
	if err := json.Unmarshal([]byte(raw), &blocks); err == nil && len(blocks) > 0 {
		return blocks
	}

	if loc := legacyFileMarkerRe.FindStringSubmatchIndex(raw); loc != nil {
		fileName := strings.TrimSpace(raw[loc[2]:loc[3]])
		if fileName != "" {
			if !strings.HasSuffix(strings.ToLower(fileName), ".md") {
				fileName += ".md"
			}
			return []MessageBlock{
				{Type: BlockTypeText, Content: raw[:loc[0]]},
				{Type: BlockTypeFile, FileName: fileName},
			}
		}
	}

	return []MessageBlock{{Type: BlockTypeText, Content: raw}}
}

// SerializeMessageContent chuyển blocks thành chuỗi lưu vào cột content (JSON mảng block).
func SerializeMessageContent(blocks []MessageBlock) string {
	b, err := json.Marshal(blocks)
	if err != nil {
		return ""
	}
	return string(b)
}
