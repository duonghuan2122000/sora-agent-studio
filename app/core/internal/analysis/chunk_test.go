package analysis

import (
	"strings"
	"testing"
)

const sampleMD = `# Tiêu đề 1

Nội dung đoạn 1 của tiêu đề 1.

## Tiêu đề 1.1

Nội dung đoạn con 1.1.

# Tiêu đề 2

Nội dung đoạn 1 của tiêu đề 2.
`

func TestChunkMarkdown_SplitsByHeading(t *testing.T) {
	chunks := ChunkMarkdown(sampleMD, 0)

	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d: %+v", len(chunks), chunks)
	}

	wantHeadings := []string{"Tiêu đề 1", "Tiêu đề 1.1", "Tiêu đề 2"}
	for i, want := range wantHeadings {
		if chunks[i].Heading != want {
			t.Errorf("chunk[%d].Heading = %q, want %q", i, chunks[i].Heading, want)
		}
	}

	if !strings.Contains(chunks[0].Content, "Nội dung đoạn 1 của tiêu đề 1") {
		t.Errorf("chunk[0].Content missing expected text: %q", chunks[0].Content)
	}
	if !strings.Contains(chunks[1].Content, "Nội dung đoạn con 1.1") {
		t.Errorf("chunk[1].Content missing expected text: %q", chunks[1].Content)
	}
}

func TestChunkMarkdown_RespectsMaxSize(t *testing.T) {
	longParagraph := strings.Repeat("a", 50)
	md := "# H\n\n" + longParagraph + "\n\n" + longParagraph + "\n\n" + longParagraph + "\n"

	chunks := ChunkMarkdown(md, 60)

	if len(chunks) < 2 {
		t.Fatalf("expected content to be split into multiple chunks, got %d", len(chunks))
	}
	for i, c := range chunks {
		if len(c.Content) > 60 {
			t.Errorf("chunk[%d] length %d exceeds maxChunkSize 60", i, len(c.Content))
		}
		if c.Heading != "H" {
			t.Errorf("chunk[%d].Heading = %q, want %q", i, c.Heading, "H")
		}
	}
}

func TestChunkMarkdown_NoHeading(t *testing.T) {
	chunks := ChunkMarkdown("chỉ là văn bản thường, không heading.\n", 0)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0].Heading != "" {
		t.Errorf("expected empty heading, got %q", chunks[0].Heading)
	}
}

func TestChunkMarkdown_Empty(t *testing.T) {
	chunks := ChunkMarkdown("", 0)
	if len(chunks) != 0 {
		t.Fatalf("expected 0 chunks for empty content, got %d", len(chunks))
	}
}
