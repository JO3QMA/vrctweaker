package usecase

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // register GIF decoder (first frame for still thumbnails)
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"io"
	"os"
	"path/filepath"
	"strings"

	"vrchat-tweaker/internal/domain/media"

	"golang.org/x/image/draw"
)

const (
	screenshotThumbMaxEdge      = 400
	screenshotThumbJPEGQuality  = 80
	screenshotMaxSourceBytes    = 40 << 20 // 40 MiB
	screenshotGIFMaxSourceBytes = 128 << 20
)

var (
	errScreenshotNotFound = errors.New("screenshot not found")
)

func isJpegBlob(b []byte) bool {
	return len(b) >= 3 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff
}

// prepareScreenshotThumbnailJPEG loads or generates the JPEG thumbnail bytes for id.
// One code path avoids duplicate GetByID/Stat/GetThumbnail and the TOCTOU from comparing
// an outer stat against a thumbnail written from a later stat.
func (uc *MediaUseCase) prepareScreenshotThumbnailJPEG(ctx context.Context, id string) (outBytes []byte, err error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("screenshot id is empty")
	}
	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, errScreenshotNotFound
	}

	path := filepath.Clean(s.FilePath)
	ext := strings.ToLower(filepath.Ext(path))
	if !media.IsGalleryImageExt(ext) {
		return nil, fmt.Errorf("unsupported image extension: %s", ext)
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat screenshot file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("screenshot path is not a regular file")
	}
	sourceSize := info.Size()
	earlyMax := int64(screenshotMaxSourceBytes)
	if media.IsGalleryGIFPath(path) {
		earlyMax = screenshotGIFMaxSourceBytes
	}
	if sourceSize > earlyMax {
		return nil, fmt.Errorf("screenshot file too large")
	}
	sourceModUnix := info.ModTime().Unix()

	cached, err := uc.repo.GetThumbnail(ctx, id)
	if err != nil {
		return nil, err
	}
	if cached != nil && cached.SourceSize == sourceSize && cached.SourceModUnix == sourceModUnix && isJpegBlob(cached.JpegBlob) {
		return cached.JpegBlob, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open screenshot: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("close screenshot: %w", cerr))
		}
	}()

	cfg, cfgFormat, err := image.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("decode image config: %w", err)
	}
	if dimErr := validateGalleryExportDimensions(cfg.Width, cfg.Height); dimErr != nil {
		return nil, dimErr
	}
	maxSourceBytes := int64(screenshotMaxSourceBytes)
	if cfgFormat == "gif" || media.IsGalleryGIFPath(path) {
		maxSourceBytes = screenshotGIFMaxSourceBytes
	}
	if sourceSize > maxSourceBytes {
		return nil, fmt.Errorf("screenshot file too large")
	}
	if _, seekErr := f.Seek(0, io.SeekStart); seekErr != nil {
		return nil, fmt.Errorf("rewind screenshot: %w", seekErr)
	}

	limited := io.LimitReader(f, maxSourceBytes+1)
	img, format, err := image.Decode(limited)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	if format != "png" && format != "jpeg" && format != "gif" {
		return nil, fmt.Errorf("unsupported decoded format: %s", format)
	}

	out := resizeScreenshotThumb(img)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: screenshotThumbJPEGQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}
	jpegBytes := buf.Bytes()

	thumb := &media.ScreenshotThumbnail{
		JpegBlob:      jpegBytes,
		SourceSize:    sourceSize,
		SourceModUnix: sourceModUnix,
	}
	if err := uc.repo.UpsertThumbnail(ctx, id, thumb); err != nil {
		return nil, err
	}
	return jpegBytes, nil
}

// EnsureScreenshotThumbnail decodes the screenshot file, builds a JPEG thumbnail,
// and upserts it into the repository when missing or stale (by source size+mtime).
func (uc *MediaUseCase) EnsureScreenshotThumbnail(ctx context.Context, id string) error {
	_, err := uc.prepareScreenshotThumbnailJPEG(ctx, id)
	return err
}

// ScreenshotThumbnailDataURL returns a JPEG data URL for WebView. It returns the
// cache when valid for the current file size and mtime; otherwise it generates
// and stores a thumbnail (same rules as EnsureScreenshotThumbnail), including
// legacy rows ingested before thumbnail support.
func (uc *MediaUseCase) ScreenshotThumbnailDataURL(ctx context.Context, id string) (string, error) {
	jpegBytes, err := uc.prepareScreenshotThumbnailJPEG(ctx, id)
	if err != nil {
		return "", err
	}
	enc := base64.StdEncoding.EncodeToString(jpegBytes)
	return "data:image/jpeg;base64," + enc, nil
}

func resizeScreenshotThumb(img image.Image) image.Image {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return img
	}
	if w <= screenshotThumbMaxEdge && h <= screenshotThumbMaxEdge {
		return img
	}
	var nw, nh int
	if w >= h {
		nw = screenshotThumbMaxEdge
		nh = int((int64(h) * int64(screenshotThumbMaxEdge)) / int64(w))
		if nh < 1 {
			nh = 1
		}
	} else {
		nh = screenshotThumbMaxEdge
		nw = int((int64(w) * int64(screenshotThumbMaxEdge)) / int64(h))
		if nw < 1 {
			nw = 1
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)
	return dst
}
