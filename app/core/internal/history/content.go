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

// maxUnwrapDepth giới hạn số lần unwrap JSON lồng (K3-04) — tránh vòng lặp vô hạn/DoS nhẹ với
// input cố ý lồng sâu. Case thực tế quan sát được (model yếu tự bọc 2 lớp) chỉ cần 2, chừa dư 1.
const maxUnwrapDepth = 3

// isRealBlock báo inner có phải kết quả parse JSON mảng MessageBlock thật (K3-04), không phải
// mảng JSON hợp lệ nhưng tình cờ không đúng cấu trúc (vd [1,2,3], [{"khong_phai":"block"}] —
// json.Unmarshal vẫn "thành công" với Type/Content rỗng do field không khớp bị bỏ qua).
func isRealBlock(inner []types.MessageBlock) bool {
	return len(inner) > 0 && inner[0].Type != ""
}

// tryParseBlocks thử parse s thành mảng MessageBlock, bỏ qua code-fence markdown bọc ngoài nếu
// có (như ParseMessageContent) — dùng chung cho lớp ngoài lẫn vòng lặp unwrap (K3-04).
func tryParseBlocks(s string) ([]types.MessageBlock, bool) {
	candidate := s
	if m := jsonFenceRe.FindStringSubmatch(s); m != nil {
		candidate = m[1]
	}
	var blocks []types.MessageBlock
	if err := json.Unmarshal([]byte(candidate), &blocks); err == nil && isRealBlock(blocks) {
		return blocks, true
	}
	return nil, false
}

// ParseMessageContent đọc content đã lưu trong DB, trả về danh sách block, đọc được cả 3
// dạng: JSON mảng block (mới, có thể bọc trong code fence markdown), plain text cũ (1 block
// text), text có chỉ báo file cũ (2 block: text + file). Dữ liệu không khớp dạng nào (kể cả
// JSON hỏng) → 1 block text nguyên văn, không bao giờ lỗi/mất dữ liệu (FR-004, V2-01/V2-02).
// Model yếu đôi khi tự lồng thêm 1 lớp JSON vào Content của block text (K3-04) — nếu lớp ngoài
// parse ra đúng 1 block text duy nhất mà Content của nó cũng là JSON mảng block hợp lệ, tiếp
// tục unwrap tới khi hết lồng được hoặc chạm maxUnwrapDepth.
func ParseMessageContent(raw string) []types.MessageBlock {
	if blocks, ok := tryParseBlocks(raw); ok {
		for i := 1; i < maxUnwrapDepth; i++ {
			if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText {
				break
			}
			inner, ok := tryParseBlocks(blocks[0].Content)
			if !ok {
				break
			}
			blocks = inner
		}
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
