package analysis

import (
	"strings"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		content string
		want    int
	}{
		{"", 0},
		{"abcd", 1},
		{"abcde", 2},
		{strings.Repeat("a", 4000), 1000},
	}
	for _, c := range cases {
		got := EstimateTokens(c.content)
		if got != c.want {
			t.Errorf("EstimateTokens(%q len=%d) = %d, want %d", c.content[:min(len(c.content), 10)], len(c.content), got, c.want)
		}
	}
}

func TestIsSmallFile(t *testing.T) {
	small := strings.Repeat("a", 100)   // ~25 token
	large := strings.Repeat("a", 20000) // ~5000 token

	if !IsSmallFile(small, 0) {
		t.Errorf("expected small content to be small with default threshold")
	}
	if IsSmallFile(large, 0) {
		t.Errorf("expected large content to NOT be small with default threshold")
	}
	if !IsSmallFile(large, 10000) {
		t.Errorf("expected large content to be small with higher custom threshold")
	}
}

func TestBuildDirectPrompt(t *testing.T) {
	prompt := BuildDirectPrompt("a.md", "nội dung", "câu hỏi gì đó")
	if !strings.Contains(prompt, "a.md") || !strings.Contains(prompt, "nội dung") || !strings.Contains(prompt, "câu hỏi gì đó") {
		t.Errorf("prompt missing expected parts: %q", prompt)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
