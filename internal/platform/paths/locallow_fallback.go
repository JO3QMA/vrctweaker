package paths

import (
	"fmt"
	"path/filepath"
	"strings"
)

// localAppDataLowFallback builds LocalLow from LOCALAPPDATA's sibling, then USERPROFILE.
// A relative LOCALAPPDATA has no parent directory (filepath.Dir returns "."), so it is not used.
func localAppDataLowFallback(localAppData, userProfile string) (string, error) {
	dir := strings.TrimSpace(localAppData)
	if dir != "" {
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
