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

func (a *App) resolveScreenshotExportPath(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("screenshot id is empty")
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
	return path, nil
}

func toGalleryExportOptions(dto ScreenshotExportOptionsDTO) usecase.GalleryExportOptions {
	opts := usecase.GalleryExportOptions{
		MaxLongEdge:    dto.MaxLongEdge,
		Format:         dto.Format,
		JPEGQuality:    dto.JPEGQuality,
		TargetMaxBytes: dto.TargetMaxBytes,
		OutputDir:      dto.OutputDir,
		AutoMode:       dto.AutoMode,
	}
	if dto.Crop != nil {
		opts.Crop = &usecase.ImageCropRect{
			X: dto.Crop.X,
			Y: dto.Crop.Y,
			W: dto.Crop.Width,
			H: dto.Crop.Height,
		}
	}
	return opts
}

func toScreenshotExportResultDTO(r usecase.GalleryExportResult) ScreenshotExportResultDTO {
	return ScreenshotExportResultDTO{
		OutputPath:          r.OutputPath,
		Width:               r.Width,
		Height:              r.Height,
		ByteSize:            r.ByteSize,
		UnadjustedByteSize:  r.UnadjustedByteSize,
		AutoReducedQuality:  r.AutoReducedQuality,
		AutoReducedLongEdge: r.AutoReducedLongEdge,
		JPEGQuality:         r.JPEGQuality,
	}
}

// ScreenshotExportPreviewDataURL returns a JPEG data URL sized for the export dialog preview (max long edge in pixels).
func (a *App) ScreenshotExportPreviewDataURL(id string, maxLongEdgePx int) (string, error) {
	if err := a.requireReady(); err != nil {
		return "", err
	}
	path, err := a.resolveScreenshotExportPath(id)
	if err != nil {
		return "", err
	}
	if maxLongEdgePx < 1 {
		maxLongEdgePx = 1
	}
	dataURL, _, _, err := usecase.ExportPreviewJPEGDataURL(path, maxLongEdgePx)
	if err != nil {
		return "", err
	}
	return dataURL, nil
}

// GetScreenshotImageDimensions returns source image width and height in pixels.
func (a *App) GetScreenshotImageDimensions(id string) (*ScreenshotImageDimensionsDTO, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	path, err := a.resolveScreenshotExportPath(id)
	if err != nil {
		return nil, err
	}
	w, h, err := usecase.ImageFileDimensions(path)
	if err != nil {
		return nil, err
	}
	return &ScreenshotImageDimensionsDTO{Width: w, Height: h}, nil
}

// EstimateScreenshotExport encodes in memory and returns size/dimensions without writing a file.
// JPEG/PNG metadata from the source is not preserved in the output (re-encoded).
func (a *App) EstimateScreenshotExport(id string, opts ScreenshotExportOptionsDTO) (*ScreenshotExportResultDTO, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	path, err := a.resolveScreenshotExportPath(id)
	if err != nil {
		return nil, err
	}
	res, err := usecase.EstimateGalleryExport(path, toGalleryExportOptions(opts))
	if err != nil {
		return nil, err
	}
	out := toScreenshotExportResultDTO(res)
	return &out, nil
}

// ExportScreenshotForSharing writes a new file alongside the source (never overwrites the original).
// JPEG/PNG metadata from the source is not preserved in the output (re-encoded).
func (a *App) ExportScreenshotForSharing(id string, opts ScreenshotExportOptionsDTO) (*ScreenshotExportResultDTO, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	path, err := a.resolveScreenshotExportPath(id)
	if err != nil {
		return nil, err
	}
	res, err := usecase.ExportGalleryImage(path, toGalleryExportOptions(opts))
	if err != nil {
		return nil, err
	}
	out := toScreenshotExportResultDTO(res)
	return &out, nil
}

// RevealExportedFile opens the file manager at the exported file when supported.
func (a *App) RevealExportedFile(path string) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("path is empty")
	}
	path = filepath.Clean(path)
	root := a.resolveVRChatPictureWatchRoot()
	prefix := media.PictureFolderPathPrefix(root)
	if err := validateExportedRevealPath(path, prefix); err != nil {
		return err
	}
	return desktop.RevealInFileManager(path)
}
