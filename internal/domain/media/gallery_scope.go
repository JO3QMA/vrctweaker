package media

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// PictureFolderPathPrefix returns the FilePathPrefix value for listing screenshots
// under pictureFolderRoot without matching sibling paths (e.g. VRChat vs VRChat_old).
func PictureFolderPathPrefix(pictureFolderRoot string) string {
	pictureFolderRoot = strings.TrimSpace(pictureFolderRoot)
	if pictureFolderRoot == "" {
		return ""
	}
	pictureFolderRoot = filepath.Clean(pictureFolderRoot)
	if pictureFolderRoot == "." {
		return ""
	}
	return pictureFolderRoot + string(filepath.Separator)
}

// PathHasGalleryScopePrefix reports whether path is under prefix.
// Case-insensitive matching is used only when caseInsensitive is true.
func PathHasGalleryScopePrefix(path, prefix string, caseInsensitive bool) bool {
	p := filepath.ToSlash(path)
	pre := filepath.ToSlash(prefix)
	if caseInsensitive {
		return strings.HasPrefix(strings.ToLower(p), strings.ToLower(pre))
	}
	return strings.HasPrefix(p, pre)
}

// ScreenshotPathInGalleryScope rejects empty prefixes and paths outside prefix.
// Windows uses case-insensitive matching; other platforms are case-sensitive.
func ScreenshotPathInGalleryScope(path, prefix string) error {
	if prefix == "" {
		return fmt.Errorf("gallery scope is unresolved")
	}
	if !PathHasGalleryScopePrefix(path, prefix, runtime.GOOS == "windows") {
		return fmt.Errorf("path is out of gallery scope")
	}
	return nil
}
