package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteMarkdownToPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.md")

	if err := writeMarkdownToPath(path, "## tiêu đề\nnội dung"); err != nil {
		t.Fatalf("writeMarkdownToPath: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("đọc lại file đã ghi: %v", err)
	}
	if string(got) != "## tiêu đề\nnội dung" {
		t.Fatalf("nội dung ghi ra không khớp: %q", got)
	}
}
