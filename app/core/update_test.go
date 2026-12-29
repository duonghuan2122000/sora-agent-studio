package main

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

func TestMapUpdateCheck_CoBanMoi(t *testing.T) {
	rel := &updater.Release{
		Version:  "2.0.0",
		Metadata: map[string]any{"github.asset.url": "https://example.com/binary"},
	}

	result, shouldEmit, err := mapUpdateCheck(rel, nil)
	if err != nil {
		t.Fatalf("lỗi không mong đợi: %v", err)
	}
	if !shouldEmit {
		t.Fatal("muốn shouldEmit = true khi có release mới")
	}
	if !result.Available || result.Version != "2.0.0" || result.DownloadURL != "https://example.com/binary" {
		t.Fatalf("result = %+v, không đúng", result)
	}
}

func TestMapUpdateCheck_KhongCoBanMoi(t *testing.T) {
	result, shouldEmit, err := mapUpdateCheck(nil, nil)
	if err != nil {
		t.Fatalf("lỗi không mong đợi: %v", err)
	}
	if shouldEmit {
		t.Fatal("muốn shouldEmit = false khi không có release mới")
	}
	if result.Available {
		t.Fatalf("result.Available = true, muốn false")
	}
}

func TestMapUpdateCheck_Loi_KhongCrash(t *testing.T) {
	result, shouldEmit, err := mapUpdateCheck(nil, errors.New("mô phỏng lỗi mạng"))
	if err == nil {
		t.Fatal("muốn trả lỗi khi Check() lỗi")
	}
	if shouldEmit {
		t.Fatal("muốn shouldEmit = false khi lỗi")
	}
	if result.Available {
		t.Fatalf("result.Available = true, muốn false khi lỗi")
	}
}
