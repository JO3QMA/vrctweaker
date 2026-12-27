//go:build windows

package paths

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// LocalAppDataLowDir returns %USERPROFILE%\AppData\LocalLow.
// Prefers SHGetKnownFolderPath(FOLDERID_LocalAppDataLow); falls back to the LOCALAPPDATA sibling.
func LocalAppDataLowDir() (string, error) {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppDataLow, 0); err == nil && p != "" {
		return p, nil
	}
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		return filepath.Join(filepath.Dir(dir), "LocalLow"), nil
	}
	return "", fmt.Errorf("LocalLow directory not found")
}

// UnityTempDir returns LocalLow\Unity\Temp.
func UnityTempDir() (string, error) {
	low, err := LocalAppDataLowDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(low, "Unity", "Temp"), nil
}
