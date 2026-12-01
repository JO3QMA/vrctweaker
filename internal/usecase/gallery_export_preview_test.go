package usecase

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestExportPreviewJPEG_respectsMaxLongEdge(t *testing.T) {
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	src := filepath.Join(root, "ok-1920x1080.jpg")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	const wantMax = 1300
	data, w, h, err := ExportPreviewJPEG(src, wantMax)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("expected jpeg bytes")
	}
	long := w
	if h > long {
		long = h
	}
	if long > wantMax {
		t.Fatalf("output long edge %d exceeds max %d", long, wantMax)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != w || cfg.Height != h {
		t.Fatalf("metadata %dx%d vs reported %dx%d", cfg.Width, cfg.Height, w, h)
	}
	_, _, _, err = ExportPreviewJPEG(src, wantMax)
	if err != nil {
		t.Fatal(err)
	}
}

func resetExportPreviewJPEGCacheForTest(maxEntries int) func() {
	prev := exportPreviewJPEGCache.Load()
	exportPreviewJPEGCache.Store(newExportPreviewJPEGCacheStore(maxEntries))
	return func() {
		exportPreviewJPEGCache.Store(prev)
	}
}

func TestExportPreviewJPEG_cacheLRUEvictsOldest(t *testing.T) {
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	src := filepath.Join(root, "ok-1920x1080.jpg")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	restore := resetExportPreviewJPEGCacheForTest(2)
	defer restore()

	if _, _, _, err := ExportPreviewJPEG(src, 400); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := ExportPreviewJPEG(src, 500); err != nil {
		t.Fatal(err)
	}
	cache := activeExportPreviewJPEGCache()
	if cache.len() != 2 {
		t.Fatalf("cache len = %d, want 2", cache.len())
	}
	if _, _, _, err := ExportPreviewJPEG(src, 600); err != nil {
		t.Fatal(err)
	}
	cache = activeExportPreviewJPEGCache()
	if cache.len() != 2 {
		t.Fatalf("cache len after insert = %d, want 2", cache.len())
	}
	if _, ok := cache.get(exportPreviewCacheKey{
		path: src, maxEdge: 400, modUnixNano: mustFileModUnixNano(t, src), sourceSz: mustFileSize(t, src),
	}); ok {
		t.Fatal("expected oldest entry (maxEdge 400) to be evicted")
	}
	for _, edge := range []int{500, 600} {
		if _, ok := cache.get(exportPreviewCacheKey{
			path: src, maxEdge: edge, modUnixNano: mustFileModUnixNano(t, src), sourceSz: mustFileSize(t, src),
		}); !ok {
			t.Fatalf("expected maxEdge %d to remain cached", edge)
		}
	}
}

func mustFileModUnixNano(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime().UnixNano()
}

func mustFileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}
