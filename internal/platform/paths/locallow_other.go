//go:build !windows

package paths

import "fmt"

// LocalAppDataLowDir is Windows-only.
func LocalAppDataLowDir() (string, error) {
	return "", fmt.Errorf("locallow is only available on Windows")
}

// UnityTempDir is Windows-only.
func UnityTempDir() (string, error) {
	return "", fmt.Errorf("unity temp is only available on Windows")
}
