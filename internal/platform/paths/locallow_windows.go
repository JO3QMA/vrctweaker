//go:build windows

package paths

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// LocalAppDataLowDir returns %USERPROFILE%\AppData\LocalLow.
// Prefers SHGetKnownFolderPath(FOLDERID_LocalAppDataLow).
// Otherwise uses the LOCALAPPDATA sibling, then %USERPROFILE%\AppData\LocalLow.
func LocalAppDataLowDir() (string, error) {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppDataLow, 0); err == nil && p != "" {
		return p, nil
	}
	return localAppDataLowFallback(os.Getenv("LOCALAPPDATA"), os.Getenv("USERPROFILE"))
}

// UnityTempDir returns LocalLow\Unity\Temp.
func UnityTempDir() (string, error) {
	low, err := LocalAppDataLowDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(low, "Unity", "Temp"), nil
}
