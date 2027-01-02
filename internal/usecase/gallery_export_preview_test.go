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
	cached, cw, ch, err := ExportPreviewJPEG(src, wantMax)
	if err != nil {
		t.Fatal(err)
	}
	if cw != w || ch != h {
		t.Fatalf("cache hit dimensions %dx%d vs first %dx%d", cw, ch, w, h)
	}
	if !bytes.Equal(cached, data) {
		t.Fatal("expected cache hit to reuse encoded jpeg bytes")
	}
}

func resetExportPreviewJPEGCacheForTest(maxEntries int) func() {
	prev := exportPreviewJPEGCache.Load()
	exportPreviewJPEGCache.Store(newExportPreviewJPEGCacheStore(maxEntries))
	return func() {
		exportPreviewJPEGCache.Store(prev)
	}
}

func TestExportPreviewJPEG_cacheEvictsWhenOverLimit(t *testing.T) {
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	src := filepath.Join(root, "ok-1920x1080.jpg")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	restore := resetExportPreviewJPEGCacheForTest(2)
	defer restore()

	mod := mustFileModUnixNano(t, src)
	sz := mustFileSize(t, src)
	keyFor := func(edge int) exportPreviewCacheKey {
		return exportPreviewCacheKey{path: src, maxEdge: edge, modUnixNano: mod, sourceSz: sz}
	}

	first, _, _, err := ExportPreviewJPEG(src, 400)
	if err != nil {
		t.Fatal(err)
	}
	second, _, _, err := ExportPreviewJPEG(src, 500)
	if err != nil {
		t.Fatal(err)
	}
	cache := activeExportPreviewJPEGCache()
	if cache.len() != 2 {
		t.Fatalf("cache len = %d, want 2", cache.len())
	}

	hit, _, _, err := ExportPreviewJPEG(src, 400)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(hit, first) {
		t.Fatal("expected cache hit to reuse encoded jpeg for maxEdge 400")
	}

	if _, _, _, err := ExportPreviewJPEG(src, 600); err != nil {
		t.Fatal(err)
	}
	cache = activeExportPreviewJPEGCache()
	if cache.len() != 2 {
		t.Fatalf("cache len after insert = %d, want 2", cache.len())
	}
	if _, ok := cache.get(keyFor(600)); !ok {
		t.Fatal("expected newly inserted maxEdge 600 to be cached")
	}
	remaining := 0
	for _, edge := range []int{400, 500} {
		if _, ok := cache.get(keyFor(edge)); ok {
			remaining++
		}
	}
	if remaining != 1 {
		t.Fatalf("expected exactly one of the previous entries to remain, got %d", remaining)
	}

	if _, ok := cache.get(keyFor(500)); ok {
		hit500, _, _, err := ExportPreviewJPEG(src, 500)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(hit500, second) {
			t.Fatal("expected remaining maxEdge 500 entry to be reused")
		}
	}
}

func TestExportPreviewJPEGCacheStore_concurrentGetAdd(t *testing.T) {
	store := newExportPreviewJPEGCacheStore(2)
	keyA := exportPreviewCacheKey{path: "a.jpg", maxEdge: 100, modUnixNano: 1, sourceSz: 10}
	keyB := exportPreviewCacheKey{path: "b.jpg", maxEdge: 200, modUnixNano: 2, sourceSz: 20}
	valA := exportPreviewCacheVal{jpeg: []byte("aaa"), w: 1, h: 1}
	valB := exportPreviewCacheVal{jpeg: []byte("bbb"), w: 2, h: 2}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			store.add(keyA, valA)
			store.get(keyA)
			store.len()
		}
	}()
	for i := 0; i < 200; i++ {
		store.add(keyB, valB)
		store.get(keyB)
		if n := store.len(); n < 1 || n > 2 {
			t.Fatalf("cache len = %d, want 1..2", n)
		}
	}
	<-done
	if n := store.len(); n < 1 || n > 2 {
		t.Fatalf("final cache len = %d, want 1..2", n)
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
