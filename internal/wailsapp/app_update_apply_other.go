//go:build !windows

package wailsapp

// ApplyAppUpdate is only supported on Windows.
func (a *App) ApplyAppUpdate(latestVersion string) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.appUpdate == nil {
		return errAppUpdateNotInitialized
	}
	return a.appUpdate.ApplyUpdate(a.ctx, latestVersion)
}
