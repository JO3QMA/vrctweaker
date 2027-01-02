package paths

import (
	"fmt"
	"path/filepath"
	"strings"
)

// localAppDataLowFallback builds LocalLow from LOCALAPPDATA's sibling, then USERPROFILE.
// Only an absolute LOCALAPPDATA is used as the LocalLow sibling. Relative values fall back to USERPROFILE.
func localAppDataLowFallback(localAppData, userProfile string) (string, error) {
	dir := filepath.Clean(strings.TrimSpace(localAppData))
	if filepath.IsAbs(dir) {
		parent := filepath.Dir(dir)
		if parent != "" && parent != "." && parent != dir {
			return filepath.Join(parent, "LocalLow"), nil
		}
	}
	home := strings.TrimSpace(userProfile)
	if home != "" && home != "." && filepath.IsAbs(home) {
		return filepath.Join(home, "AppData", "LocalLow"), nil
	}
	return "", fmt.Errorf("locallow directory not found")
}
