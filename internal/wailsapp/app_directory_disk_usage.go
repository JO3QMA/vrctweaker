package wailsapp

import (
	"vrchat-tweaker/internal/usecase"
)

// GetVRChatConfigDiskUsage returns directory and volume usage for cache or picture output.
// kind must be "cache" or "picture" (saved config.json paths; empty fields use platform defaults).
func (a *App) GetVRChatConfigDiskUsage(kind string) (usecase.DirectoryDiskUsageDTO, error) {
	if err := a.requireReady(); err != nil {
		return usecase.DirectoryDiskUsageDTO{}, err
	}
	if a.diskUsage == nil {
		return usecase.DirectoryDiskUsageDTO{}, usecase.ErrDiskUsageFailed
	}
	return a.diskUsage.Get(kind)
}
