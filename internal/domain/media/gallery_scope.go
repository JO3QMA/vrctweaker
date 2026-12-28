package media

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrGalleryScopeUnresolved is returned when the gallery prefix is empty.
var ErrGalleryScopeUnresolved = errors.New("gallery scope is unresolved")

// ErrPathOutOfGalleryScope is returned when a path is outside the gallery prefix.
var ErrPathOutOfGalleryScope = errors.New("path is out of gallery scope")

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
// prefix must keep its trailing separator; it is not cleaned.
// An empty prefix never matches. path is cleaned before comparison.
// Case-insensitive matching is used only when caseInsensitive is true.
func PathHasGalleryScopePrefix(path, prefix string, caseInsensitive bool) bool {
	if prefix == "" {
		return false
	}
	path = filepath.Clean(path)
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
		return ErrGalleryScopeUnresolved
	}
	if !PathHasGalleryScopePrefix(path, prefix, runtime.GOOS == "windows") {
		return ErrPathOutOfGalleryScope
	}
	return nil
}
