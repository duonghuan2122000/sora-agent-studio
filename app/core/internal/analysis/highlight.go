package analysis

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"sora-agent-studio/core/pkg/types"
)

// BuildHighlightPrompt ghép nội dung .md (đã có từ GetOrConvert - D-04) của file Excel
// thành prompt yêu cầu LLM tóm tắt 3-5 chỉ số nổi bật, trả về đúng JSON theo schema
// cho App.AnalyzeHighlights (A-06).
func BuildHighlightPrompt(fileName, mdContent string) string {
	return fmt.Sprintf(
		"Dữ liệu bảng tính %q (định dạng Markdown):\n\n%s\n\n"+
			"Hãy tóm tắt 3 đến 5 chỉ số nổi bật nhất từ dữ liệu trên (số liệu, xu hướng, bất thường...). "+
			"Chỉ trả về JSON hợp lệ theo đúng schema sau, không kèm giải thích hay markdown code fence:\n"+
			`{"cards":[{"label":"tên chỉ số","value":"giá trị","note":"ghi chú ngắn, có thể để trống"}]}`,
		fileName, mdContent,
	)
}

// ParseHighlightResult đọc nội dung trả lời của LLM (kỳ vọng là JSON theo schema của
// BuildHighlightPrompt, có thể LLM vẫn bọc trong ```json ... ``` dù đã dặn không làm vậy)
// thành types.HighlightResult. Trả về lỗi nếu không parse được hoặc không có chỉ số nào.
func ParseHighlightResult(raw string) (types.HighlightResult, error) {
	cleaned := stripCodeFence(raw)

	var result types.HighlightResult
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return types.HighlightResult{}, fmt.Errorf("không đọc được JSON chỉ số nổi bật: %w", err)
	}
	if len(result.Cards) == 0 {
		return types.HighlightResult{}, errors.New("LLM không trả về chỉ số nổi bật nào")
	}
	return result, nil
}

// stripCodeFence bỏ bọc ```json ... ``` hoặc ``` ... ``` nếu có, trả về phần JSON bên trong.
func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	if i := strings.Index(s, "\n"); i != -1 && !strings.HasPrefix(strings.TrimSpace(s[:i]), "{") {
		s = s[i+1:]
	}
	s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	return strings.TrimSpace(s)
}
