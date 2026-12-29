package main

import (
	"github.com/wailsapp/wails/v3/pkg/updater"

	"sora-agent-studio/core/pkg/types"
)

// mapUpdateCheck chuyển kết quả updater.Check() sang types.UpdateCheckResult.
// Trả thêm shouldEmit = true chỉ khi có bản mới (Available = true) — tách
// thuần khỏi App/application.App để test không cần dựng Updater thật (U-06).
func mapUpdateCheck(rel *updater.Release, err error) (types.UpdateCheckResult, bool, error) {
	if err != nil {
		return types.UpdateCheckResult{}, false, err
	}
	if rel == nil {
		return types.UpdateCheckResult{Available: false}, false, nil
	}

	downloadURL, _ := rel.Metadata["github.asset.url"].(string)
	return types.UpdateCheckResult{
		Available:   true,
		Version:     rel.Version,
		DownloadURL: downloadURL,
	}, true, nil
}
