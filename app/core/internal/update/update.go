// Package update cấu hình updater chính thức của Wails v3 (app.Updater) trỏ
// về GitHub Releases của dự án, so sánh version hiện tại với release mới
// nhất. Chưa gồm UI thông báo/tải cập nhật hay ký số (xem U-05).
package update

import (
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// Config trả về cấu hình updater trỏ GitHub Releases của repo (dạng
// "owner/repo"), so sánh với currentVersion. Headless: không mở cửa sổ cập
// nhật (updater.WindowNone) — hạng mục này chỉ cần Check(), chưa cần UI.
func Config(repo, currentVersion string) (updater.Config, error) {
	provider, err := github.New(github.Config{Repository: repo})
	if err != nil {
		return updater.Config{}, err
	}

	return updater.Config{
		CurrentVersion: currentVersion,
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	}, nil
}
