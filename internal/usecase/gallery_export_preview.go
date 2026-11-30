package usecase

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"os"
	"sync"
)

const exportPreviewJPEGQuality = 90

type exportPreviewCacheKey struct {
	path     string
	modUnix  int64
	maxEdge  int
	sourceSz int64
}

type exportPreviewCacheVal struct {
	jpeg []byte
	w    int
	h    int
}

var exportPreviewJPEGCache sync.Map

// ExportPreviewJPEG encodes a preview JPEG from the source file scaled to maxLongEdge (CatmullRom).
// Returns JPEG bytes and output dimensions. Decoded image is cached per path+mtime+maxEdge.
func ExportPreviewJPEG(sourcePath string, maxLongEdge int) ([]byte, int, int, error) {
	if maxLongEdge < 1 {
		maxLongEdge = 1
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("stat source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, 0, 0, fmt.Errorf("source is not a regular file")
	}
	key := exportPreviewCacheKey{
		path:     sourcePath,
		modUnix:  info.ModTime().Unix(),
		maxEdge:  maxLongEdge,
		sourceSz: info.Size(),
	}
	if v, ok := exportPreviewJPEGCache.Load(key); ok {
		cv, ok := v.(exportPreviewCacheVal)
		if ok {
			return cv.jpeg, cv.w, cv.h, nil
		}
	}
	img, err := decodeGallerySourceImage(sourcePath)
	if err != nil {
		return nil, 0, 0, err
	}
	scaled := resizeMaxLongEdge(img, maxLongEdge)
	b := scaled.Bounds()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, scaled, &jpeg.Options{Quality: exportPreviewJPEGQuality}); err != nil {
		return nil, 0, 0, fmt.Errorf("encode preview jpeg: %w", err)
	}
	jpegBytes := buf.Bytes()
	w, h := b.Dx(), b.Dy()
	exportPreviewJPEGCache.Store(key, exportPreviewCacheVal{jpeg: jpegBytes, w: w, h: h})
	return jpegBytes, w, h, nil
}

// ExportPreviewJPEGDataURL returns a data URL for the preview JPEG.
func ExportPreviewJPEGDataURL(sourcePath string, maxLongEdge int) (string, int, int, error) {
	jpegBytes, w, h, err := ExportPreviewJPEG(sourcePath, maxLongEdge)
	if err != nil {
		return "", 0, 0, err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegBytes), w, h, nil
}
