package usecase

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"os"
	"sync"
	"sync/atomic"
)

const (
	exportPreviewJPEGQuality         = 90
	exportPreviewJPEGCacheMaxEntries = 32
)

type exportPreviewCacheKey struct {
	path        string
	modUnixNano int64
	maxEdge     int
	sourceSz    int64
}

type exportPreviewCacheVal struct {
	jpeg []byte
	w    int
	h    int
}

type exportPreviewJPEGCacheStore struct {
	mu         sync.Mutex
	maxEntries int
	cache      map[exportPreviewCacheKey]exportPreviewCacheVal
}

func newExportPreviewJPEGCacheStore(maxEntries int) *exportPreviewJPEGCacheStore {
	if maxEntries < 1 {
		maxEntries = 1
	}
	return &exportPreviewJPEGCacheStore{
		maxEntries: maxEntries,
		cache:      make(map[exportPreviewCacheKey]exportPreviewCacheVal, maxEntries),
	}
}

func (s *exportPreviewJPEGCacheStore) get(key exportPreviewCacheKey) (exportPreviewCacheVal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val, ok := s.cache[key]
	return val, ok
}

func (s *exportPreviewJPEGCacheStore) add(key exportPreviewCacheKey, val exportPreviewCacheVal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.cache[key]; !exists && len(s.cache) >= s.maxEntries {
		for evictKey := range s.cache {
			delete(s.cache, evictKey)
			break
		}
	}
	s.cache[key] = val
}

func (s *exportPreviewJPEGCacheStore) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.cache)
}

var exportPreviewJPEGCache atomic.Pointer[exportPreviewJPEGCacheStore]

func init() {
	exportPreviewJPEGCache.Store(newExportPreviewJPEGCacheStore(exportPreviewJPEGCacheMaxEntries))
}

func activeExportPreviewJPEGCache() *exportPreviewJPEGCacheStore {
	return exportPreviewJPEGCache.Load()
}

// ExportPreviewJPEG encodes a preview JPEG from the source file scaled to maxLongEdge (CatmullRom).
// Returns JPEG bytes and output dimensions. Encoded previews are cached per path, mtime (nanosecond), size, and maxEdge, dropping one entry when the cache is full.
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
		path:        sourcePath,
		modUnixNano: info.ModTime().UnixNano(),
		maxEdge:     maxLongEdge,
		sourceSz:    info.Size(),
	}
	cache := activeExportPreviewJPEGCache()
	if cv, ok := cache.get(key); ok {
		return cv.jpeg, cv.w, cv.h, nil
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
	cache.add(key, exportPreviewCacheVal{jpeg: jpegBytes, w: w, h: h})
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
