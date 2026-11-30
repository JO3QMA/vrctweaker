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
