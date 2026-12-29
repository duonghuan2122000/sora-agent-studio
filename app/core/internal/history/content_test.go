package history

import (
	"testing"

	"sora-agent-studio/core/pkg/types"
)

func TestParseMessageContentJSONBlockHopLe(t *testing.T) {
	raw := `[{"type":"text","content":"abc"},{"type":"file","content":"","filename":"demo.md"}]`
	blocks := ParseMessageContent(raw)
	if len(blocks) != 2 {
		t.Fatalf("expected 2 block, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Type != types.BlockTypeText || blocks[0].Content != "abc" {
		t.Fatalf("sai block[0], got %+v", blocks[0])
	}
	if blocks[1].Type != types.BlockTypeFile || blocks[1].FileName != "demo.md" {
		t.Fatalf("sai block[1], got %+v", blocks[1])
	}
}

func TestParseMessageContentPlainTextCu(t *testing.T) {
	raw := "Hôm nay là thứ Ba."
	blocks := ParseMessageContent(raw)
	if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText || blocks[0].Content != raw {
		t.Fatalf("expected 1 block text nguyên văn, got %+v", blocks)
	}
}

func TestParseMessageContentMarkerCu(t *testing.T) {
	raw := "## Tóm tắt\n\nNội dung thật.\n<!--sora-file:tom-tat.md-->"
	blocks := ParseMessageContent(raw)
	if len(blocks) != 2 {
		t.Fatalf("expected 2 block, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Type != types.BlockTypeText || blocks[0].Content != "## Tóm tắt\n\nNội dung thật." {
		t.Fatalf("sai block text, got %+v", blocks[0])
	}
	if blocks[1].Type != types.BlockTypeFile || blocks[1].FileName != "tom-tat.md" {
		t.Fatalf("sai block file, got %+v", blocks[1])
	}
}

func TestParseMessageContentMarkerCuThieuDuoiMd(t *testing.T) {
	raw := "nội dung\n<!--sora-file:tom-tat-->"
	blocks := ParseMessageContent(raw)
	if len(blocks) != 2 || blocks[1].FileName != "tom-tat.md" {
		t.Fatalf("expected tự thêm .md, got %+v", blocks)
	}
}

func TestParseMessageContentRong(t *testing.T) {
	blocks := ParseMessageContent("")
	if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText || blocks[0].Content != "" {
		t.Fatalf("expected 1 block text rỗng, got %+v", blocks)
	}
}

func TestParseMessageContentDuLieuHong(t *testing.T) {
	cases := []string{"{khong phai json hop le", "123", `"chỉ là chuỗi json"`, "[]"}
	for _, raw := range cases {
		blocks := ParseMessageContent(raw)
		if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText || blocks[0].Content != raw {
			t.Fatalf("input %q: expected fallback 1 block text nguyên văn, got %+v", raw, blocks)
		}
	}
}

func TestSerializeThenParseRoundtrip(t *testing.T) {
	original := []types.MessageBlock{
		{Type: types.BlockTypeText, Content: "đoạn giới thiệu"},
		{Type: types.BlockTypeFile, FileName: "bao-cao.md", Content: "# Báo cáo\n\nnội dung"},
	}
	raw := SerializeMessageContent(original)
	parsed := ParseMessageContent(raw)
	if len(parsed) != len(original) {
		t.Fatalf("expected %d block sau roundtrip, got %d: %+v", len(original), len(parsed), parsed)
	}
	for i := range original {
		if parsed[i] != original[i] {
			t.Fatalf("block[%d] không khớp sau roundtrip: want %+v, got %+v", i, original[i], parsed[i])
		}
	}
}
