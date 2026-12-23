//go:build windows

package wailsapp

// ApplyAppUpdate downloads and applies the release for latestVersion, then quits for restart.
func (a *App) ApplyAppUpdate(latestVersion string) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.appUpdate == nil {
		return errAppUpdateNotInitialized
	}
	if err := a.appUpdate.ApplyUpdate(a.ctx, latestVersion); err != nil {
		return err
	}
	a.quitApplication()
	return nil
}
