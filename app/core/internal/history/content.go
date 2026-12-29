package history

import (
	"encoding/json"
	"regexp"
	"strings"

	"sora-agent-studio/core/pkg/types"
)

// legacyFileMarkerRe khớp chỉ báo file kết quả theo cách lưu cũ (V-06): dòng
// <!--sora-file:ten-file.md--> ở cuối content. internal/history không import được
// package main (app.go) nên khai lại regex này — chấp nhận trùng lặp nhỏ để đọc đúng
// dữ liệu cũ, thay vì tái cấu trúc app.go ngoài phạm vi V2-01.
var legacyFileMarkerRe = regexp.MustCompile(`(?s)\n*<!--sora-file:([^\n>]+)-->\s*$`)

// jsonFenceRe khớp cả khối nội dung bọc trong ```json ... ``` hoặc ``` ... ``` (một số model,
// vd. qua LM Studio, luôn bọc JSON trong code fence markdown dù đã được yêu cầu không kèm text
// nào khác) — bắt nhóm phần JSON bên trong để thử parse, bỏ qua fence nếu không khớp.
var jsonFenceRe = regexp.MustCompile("(?s)^\\s*```(?:json)?\\s*\\n(.*?)\\n?```\\s*$")

// ParseMessageContent đọc content đã lưu trong DB, trả về danh sách block, đọc được cả 3
// dạng: JSON mảng block (mới, có thể bọc trong code fence markdown), plain text cũ (1 block
// text), text có chỉ báo file cũ (2 block: text + file). Dữ liệu không khớp dạng nào (kể cả
// JSON hỏng) → 1 block text nguyên văn, không bao giờ lỗi/mất dữ liệu (FR-004, V2-01/V2-02).
func ParseMessageContent(raw string) []types.MessageBlock {
	candidate := raw
	if m := jsonFenceRe.FindStringSubmatch(raw); m != nil {
		candidate = m[1]
	}
	var blocks []types.MessageBlock
	if err := json.Unmarshal([]byte(candidate), &blocks); err == nil && len(blocks) > 0 {
		return blocks
	}

	if loc := legacyFileMarkerRe.FindStringSubmatchIndex(raw); loc != nil {
		fileName := strings.TrimSpace(raw[loc[2]:loc[3]])
		if fileName != "" {
			if !strings.HasSuffix(strings.ToLower(fileName), ".md") {
				fileName += ".md"
			}
			return []types.MessageBlock{
				{Type: types.BlockTypeText, Content: raw[:loc[0]]},
				{Type: types.BlockTypeFile, FileName: fileName},
			}
		}
	}

	return []types.MessageBlock{{Type: types.BlockTypeText, Content: raw}}
}

// SerializeMessageContent chuyển blocks thành chuỗi lưu vào cột content (JSON mảng block).
func SerializeMessageContent(blocks []types.MessageBlock) string {
	b, err := json.Marshal(blocks)
	if err != nil {
		return ""
	}
	return string(b)
}
