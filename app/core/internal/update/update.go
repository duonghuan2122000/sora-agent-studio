// Package update cấu hình updater chính thức của Wails v3 (app.Updater) trỏ
// về GitHub Releases của dự án, so sánh version hiện tại với release mới
// nhất, và xác thực chữ ký Ed25519 của asset tải về (U-05). Chưa có UI
// thông báo/tải cập nhật.
package update

import (
	"encoding/hex"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// Config trả về cấu hình updater trỏ GitHub Releases của repo (dạng
// "owner/repo"), so sánh với currentVersion. Headless: không mở cửa sổ cập
// nhật (updater.WindowNone) — hạng mục này chỉ cần Check(), chưa cần UI.
//
// publicKeyHex là khoá công khai Ed25519 (hex, 32 byte) nhúng lúc build qua
// ldflags (xem main.go) — để trống khi build dev, updater vẫn chạy được
// nhưng không bắt buộc chữ ký.
func Config(repo, currentVersion, publicKeyHex string) (updater.Config, error) {
	provider, err := github.New(github.Config{Repository: repo})
	if err != nil {
		return updater.Config{}, err
	}

	var publicKey []byte
	if publicKeyHex != "" {
		publicKey, err = hex.DecodeString(publicKeyHex)
		if err != nil {
			return updater.Config{}, fmt.Errorf("update: publicKeyHex không hợp lệ: %w", err)
		}
	}

	return updater.Config{
		CurrentVersion: currentVersion,
		Providers:      []updater.Provider{WithSignature(provider, repo)},
		PublicKey:      publicKey,
		Window:         updater.WindowNone,
	}, nil
}
