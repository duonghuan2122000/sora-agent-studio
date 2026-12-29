package update

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type stubProvider struct {
	release *updater.Release
	err     error
}

func (stubProvider) Name() string { return "stub" }

func (s stubProvider) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	return s.release, s.err
}

func (stubProvider) Download(context.Context, *updater.Release, io.Writer, func(written, total int64)) error {
	return nil
}

func withFakeFetch(t *testing.T, fn func(ctx context.Context, url string) ([]byte, error)) {
	t.Helper()
	old := fetchSigBytes
	fetchSigBytes = fn
	t.Cleanup(func() { fetchSigBytes = old })
}

func TestWithSignature_GanDungVerification(t *testing.T) {
	withFakeFetch(t, func(ctx context.Context, url string) ([]byte, error) {
		return []byte("chu-ky-gia-lap"), nil
	})

	inner := stubProvider{release: &updater.Release{
		Version:  "2.0.0",
		Artifact: updater.Artifact{Filename: "sora-agent-studio"},
		Metadata: map[string]any{"github.release.tag": "v2.0.0"},
	}}

	rel, err := WithSignature(inner, "duonghuan2122000/sora-agent-studio").Check(context.Background(), updater.CheckRequest{})
	if err != nil {
		t.Fatalf("Check() lỗi không mong đợi: %v", err)
	}
	if rel.Verification == nil || rel.Verification.SignatureAlgo != "ed25519" {
		t.Fatalf("Verification = %+v, muốn SignatureAlgo=ed25519", rel.Verification)
	}
	if string(rel.Verification.Signature) != "chu-ky-gia-lap" {
		t.Fatalf("Signature = %q, muốn %q", rel.Verification.Signature, "chu-ky-gia-lap")
	}
}

func TestWithSignature_KhongCoReleaseMoi(t *testing.T) {
	withFakeFetch(t, func(ctx context.Context, url string) ([]byte, error) {
		t.Fatal("không nên tải chữ ký khi không có release mới")
		return nil, nil
	})

	inner := stubProvider{release: nil, err: nil}
	rel, err := WithSignature(inner, "owner/repo").Check(context.Background(), updater.CheckRequest{})
	if err != nil {
		t.Fatalf("Check() lỗi không mong đợi: %v", err)
	}
	if rel != nil {
		t.Fatalf("Check() = %+v, muốn nil", rel)
	}
}

func TestWithSignature_LoiMangKhiTaiChuKy_KhongCrash(t *testing.T) {
	withFakeFetch(t, func(ctx context.Context, url string) ([]byte, error) {
		return nil, errors.New("mô phỏng lỗi mạng")
	})

	inner := stubProvider{release: &updater.Release{
		Version:  "2.0.0",
		Artifact: updater.Artifact{Filename: "sora-agent-studio"},
		Metadata: map[string]any{"github.release.tag": "v2.0.0"},
	}}

	rel, err := WithSignature(inner, "owner/repo").Check(context.Background(), updater.CheckRequest{})
	if err == nil {
		t.Fatal("Check() muốn trả lỗi khi tải chữ ký thất bại")
	}
	if rel != nil {
		t.Fatalf("Check() = %+v, muốn nil khi lỗi", rel)
	}
}
