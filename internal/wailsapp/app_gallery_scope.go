package wailsapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vrchat-tweaker/internal/domain/media"
	"vrchat-tweaker/internal/infrastructure/desktop"
	"vrchat-tweaker/internal/usecase"
)

// scopedGalleryPath is a cleaned file path verified to lie within the active
// VRChat picture watch root (and, for exports, under usecase.GalleryExportSubdir).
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

func screenshotPathInGalleryScope(path, prefix string) error {
	if prefix == "" {
		return fmt.Errorf("gallery scope is unresolved")
	}
	if !strings.HasPrefix(filepath.ToSlash(path), filepath.ToSlash(prefix)) {
		return fmt.Errorf("screenshot is out of gallery scope")
	}
	return nil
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
	path := filepath.Clean(s.FilePath)
	root := a.resolveVRChatPictureWatchRoot()
	prefix := media.PictureFolderPathPrefix(root)
	if scopeErr := screenshotPathInGalleryScope(path, prefix); scopeErr != nil {
		return "", scopeErr
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("screenshot file not found")
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("screenshot path is not a regular file")
	}
	return scopedGalleryPath(path), nil
}

func (a *App) resolveScopedExportRevealPath(rawPath string) (scopedGalleryPath, error) {
	path := strings.TrimSpace(rawPath)
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}
	path = filepath.Clean(path)
	root := a.resolveVRChatPictureWatchRoot()
	prefix := media.PictureFolderPathPrefix(root)
	if err := validateExportedRevealPath(path, prefix); err != nil {
		return "", err
	}
	return scopedGalleryPath(path), nil
}
