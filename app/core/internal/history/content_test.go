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

// TestParseMessageContentJSONBoKhoiFenceMarkdown: một số model (vd. qua LM Studio) luôn bọc
// JSON trong code fence ```json ... ``` dù đã được yêu cầu không kèm text nào khác — vẫn phải
// parse đúng, không rơi vào fallback hiện nguyên văn fence (bug thực tế gặp phải).
func TestParseMessageContentJSONBoKhoiFenceMarkdown(t *testing.T) {
	raw := "```json\n[{\"type\":\"file\",\"content\":\"nội dung\",\"filename\":\"demo.md\"}]\n```"
	blocks := ParseMessageContent(raw)
	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Type != types.BlockTypeFile || blocks[0].FileName != "demo.md" || blocks[0].Content != "nội dung" {
		t.Fatalf("sai block, got %+v", blocks[0])
	}
}

// TestParseMessageContentFenceKhongPhaiJson: fence không bọc JSON hợp lệ → vẫn fallback đúng 1
// block text nguyên văn (giữ nguyên cả dấu ```), không lỗi/crash.
func TestParseMessageContentFenceKhongPhaiJson(t *testing.T) {
	raw := "```json\nkhông phải JSON hợp lệ\n```"
	blocks := ParseMessageContent(raw)
	if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText || blocks[0].Content != raw {
		t.Fatalf("expected fallback 1 block text nguyên văn, got %+v", blocks)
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
