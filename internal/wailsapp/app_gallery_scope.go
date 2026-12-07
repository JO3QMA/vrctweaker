package wailsapp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"vrchat-tweaker/internal/domain/media"
	"vrchat-tweaker/internal/infrastructure/desktop"
	"vrchat-tweaker/internal/usecase"
)

// scopedGalleryPath is a symlink-resolved, cleaned regular file path verified
// to lie within the active VRChat picture watch root (and, for exports, under
// usecase.GalleryExportSubdir).
type scopedGalleryPath string

func (p scopedGalleryPath) String() string {
	return string(p)
}

var (
	galleryDesktopOpen   = desktop.OpenFileWithDefaultApp
	galleryDesktopReveal = desktop.RevealInFileManager
)

func openScopedGalleryFile(p scopedGalleryPath) error {
	return galleryDesktopOpen(p.String())
}

func revealScopedGalleryFile(p scopedGalleryPath) error {
	return galleryDesktopReveal(p.String())
}

func validateExportedRevealPath(path, galleryPrefix string) error {
	path = filepath.Clean(path)
	if err := usecase.ValidateGalleryExportedOutputPath(path); err != nil {
		return err
	}
	return screenshotPathInGalleryScope(path, galleryPrefix)
}

func pathHasScopePrefix(path, prefix string, caseInsensitive bool) bool {
	p := filepath.ToSlash(path)
	pre := filepath.ToSlash(prefix)
	if caseInsensitive {
		return strings.HasPrefix(strings.ToLower(p), strings.ToLower(pre))
	}
	return strings.HasPrefix(p, pre)
}

func screenshotPathInGalleryScope(path, prefix string) error {
	if prefix == "" {
		return fmt.Errorf("gallery scope is unresolved")
	}
	if !pathHasScopePrefix(path, prefix, runtime.GOOS == "windows") {
		return fmt.Errorf("screenshot is out of gallery scope")
	}
	return nil
}

func resolveRealPathInGalleryScope(rawPath, root string, requireExportSubdir bool) (scopedGalleryPath, error) {
	path := filepath.Clean(rawPath)
	prefix := media.PictureFolderPathPrefix(root)
	if requireExportSubdir {
		if err := validateExportedRevealPath(path, prefix); err != nil {
			return "", err
		}
	} else {
		if err := screenshotPathInGalleryScope(path, prefix); err != nil {
			return "", err
		}
	}

	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("gallery root not found")
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("screenshot file not found")
	}
	resolvedPath = filepath.Clean(resolvedPath)
	resolvedPrefix := media.PictureFolderPathPrefix(resolvedRoot)
	if requireExportSubdir {
		if scopeErr := validateExportedRevealPath(resolvedPath, resolvedPrefix); scopeErr != nil {
			return "", scopeErr
		}
	} else {
		if scopeErr := screenshotPathInGalleryScope(resolvedPath, resolvedPrefix); scopeErr != nil {
			return "", scopeErr
		}
	}

	info, err := os.Stat(resolvedPath)
	if err != nil {
		return "", fmt.Errorf("screenshot file not found")
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("screenshot path is not a regular file")
	}
	return scopedGalleryPath(resolvedPath), nil
}

func (a *App) resolveScopedScreenshotPath(id string) (scopedGalleryPath, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("screenshot id is empty")
	}
	if a.media == nil {
		return "", errAppNotInitialized
	}
	s, err := a.media.GetScreenshot(a.ctx, id)
	if err != nil {
		return "", err
	}
	if s == nil {
		return "", fmt.Errorf("screenshot not found")
	}
	return resolveRealPathInGalleryScope(s.FilePath, a.resolveVRChatPictureWatchRoot(), false)
}

func (a *App) resolveScopedExportRevealPath(rawPath string) (scopedGalleryPath, error) {
	path := strings.TrimSpace(rawPath)
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}
	return resolveRealPathInGalleryScope(path, a.resolveVRChatPictureWatchRoot(), true)
}
