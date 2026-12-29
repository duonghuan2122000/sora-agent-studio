package update

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// fetchSigBytes tải sidecar chữ ký "<asset>.sig" — var để test swap, không
// gọi mạng thật.
var fetchSigBytes = func(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d khi tải %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

// withSignature bọc một Provider: sau khi Check() tìm thấy release mới, tải
// thêm sidecar "<tên file asset>.sig" (CI ký ở job release, xem U-05) và gán
// vào Release.Verification để app.Updater tự xác thực khi tải/cài đặt.
type withSignature struct {
	updater.Provider
	repo string
}

// WithSignature trả về provider đã bọc thêm bước tải chữ ký Ed25519.
func WithSignature(p updater.Provider, repo string) updater.Provider {
	return &withSignature{Provider: p, repo: repo}
}

func (w *withSignature) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	rel, err := w.Provider.Check(ctx, req)
	if err != nil || rel == nil {
		return rel, err
	}

	tag, _ := rel.Metadata["github.release.tag"].(string)
	if tag == "" {
		return nil, fmt.Errorf("update: release thiếu metadata github.release.tag, không tải được chữ ký")
	}

	sigURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s.sig", w.repo, tag, rel.Artifact.Filename)
	sig, err := fetchSigBytes(ctx, sigURL)
	if err != nil {
		return nil, fmt.Errorf("update: tải chữ ký thất bại: %w", err)
	}

	if rel.Verification == nil {
		rel.Verification = &updater.Verification{}
	}
	rel.Verification.SignatureAlgo = "ed25519"
	rel.Verification.Signature = sig
	return rel, nil
}
