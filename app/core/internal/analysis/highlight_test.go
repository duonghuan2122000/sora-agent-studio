package analysis

import (
	"strings"
	"testing"
)

func TestBuildHighlightPrompt(t *testing.T) {
	prompt := BuildHighlightPrompt("bao-cao-q4.xlsx", "| A | B |\n|---|---|\n| 1 | 2 |")
	if !strings.Contains(prompt, "bao-cao-q4.xlsx") || !strings.Contains(prompt, "| 1 | 2 |") || !strings.Contains(prompt, `"cards"`) {
		t.Errorf("prompt missing expected parts: %q", prompt)
	}
}

func TestParseHighlightResult(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr bool
		wantLen int
	}{
		{
			name:    "json thuần",
			raw:     `{"cards":[{"label":"Doanh thu","value":"4.8 tỷ","note":"tăng"}]}`,
			wantLen: 1,
		},
		{
			name: "bọc code fence",
			raw: "```json\n" +
				`{"cards":[{"label":"Doanh thu","value":"4.8 tỷ","note":""},{"label":"Chi phí","value":"1 tỷ","note":""}]}` +
				"\n```",
			wantLen: 2,
		},
		{
			name:    "không phải JSON",
			raw:     "Đây là câu trả lời tự do, không phải JSON.",
			wantErr: true,
		},
		{
			name:    "JSON hợp lệ nhưng không có card nào",
			raw:     `{"cards":[]}`,
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := ParseHighlightResult(c.raw)
			if c.wantErr {
				if err == nil {
					t.Errorf("expected error, got result %+v", result)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result.Cards) != c.wantLen {
				t.Errorf("got %d cards, want %d", len(result.Cards), c.wantLen)
			}
		})
	}
}
