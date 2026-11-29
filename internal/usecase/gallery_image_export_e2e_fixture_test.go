package usecase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestEstimateGalleryExport_E2E3840x2160 auto-reduces under X limit with raw size above target.
func TestEstimateGalleryExport_E2E3840x2160(t *testing.T) {
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	src := filepath.Join(root, "over-3840x2160.jpg")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("fixture missing (run go test -run TestWriteGalleryExportE2EFixtures): %v", err)
	}
	cropW, cropH := 3840, 2160
	opts := GalleryExportOptions{
		Crop:           &ImageCropRect{X: 0, Y: 0, W: cropW, H: cropH},
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	}
	res, err := EstimateGalleryExport(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.ByteSize > XExportTargetBytes {
		t.Fatalf("fitted byte size %d exceeds target", res.ByteSize)
	}
	if res.UnadjustedByteSize <= XExportTargetBytes {
		t.Fatalf("expected unadjusted above target, got %d", res.UnadjustedByteSize)
	}
	if !res.AutoReducedQuality || res.AutoReducedLongEdge {
		t.Fatalf("expected quality-only reduction, got quality=%v longEdge=%v", res.AutoReducedQuality, res.AutoReducedLongEdge)
	}
	if res.Width <= 0 || res.Height <= 0 {
		t.Fatal("expected positive output dimensions")
	}
}

func TestWriteGalleryExportE2EFixtures(t *testing.T) {
	if os.Getenv("WRITE_GALLERY_EXPORT_E2E_FIXTURES") != "1" {
		t.Skip("set WRITE_GALLERY_EXPORT_E2E_FIXTURES=1 to regenerate fixtures")
	}
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	okPath := filepath.Join(root, "ok-1920x1080.jpg")
	overPath := filepath.Join(root, "over-3840x2160.jpg")
	galleryWriteTestJPEG(t, okPath, 1920, 1080)
	galleryWriteNoisyJPEG(t, overPath, 3840, 2160)

	type estimateSnapshot struct {
		Width               int   `json:"width"`
		Height              int   `json:"height"`
		ByteSize            int64 `json:"byteSize"`
		UnadjustedByteSize  int64 `json:"unadjustedByteSize"`
		AutoReducedQuality  bool  `json:"autoReducedQuality"`
		AutoReducedLongEdge bool  `json:"autoReducedLongEdge"`
		JPEGQuality         int   `json:"jpegQuality"`
	}

	crop16x9 := func(w, h int) *ImageCropRect {
		target := 16.0 / 9.0
		cropW := w
		cropH := int(float64(cropW) / target)
		if cropH > h {
			cropH = h
			cropW = int(float64(cropH) * target)
		}
		x := (w - cropW) / 2
		y := (h - cropH) / 2
		return &ImageCropRect{X: x, Y: y, W: cropW, H: cropH}
	}

	okRes, err := EstimateGalleryExport(okPath, GalleryExportOptions{
		Crop:           crop16x9(1920, 1080),
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	overRes, err := EstimateGalleryExport(overPath, GalleryExportOptions{
		Crop:           crop16x9(3840, 2160),
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}

	snap := map[string]estimateSnapshot{
		"ok1920": {
			Width: okRes.Width, Height: okRes.Height, ByteSize: okRes.ByteSize,
			UnadjustedByteSize: okRes.UnadjustedByteSize, JPEGQuality: okRes.JPEGQuality,
			AutoReducedQuality: okRes.AutoReducedQuality, AutoReducedLongEdge: okRes.AutoReducedLongEdge,
		},
		"over3840": {
			Width: overRes.Width, Height: overRes.Height, ByteSize: overRes.ByteSize,
			UnadjustedByteSize: overRes.UnadjustedByteSize, JPEGQuality: overRes.JPEGQuality,
			AutoReducedQuality: overRes.AutoReducedQuality, AutoReducedLongEdge: overRes.AutoReducedLongEdge,
		},
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "estimates.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote estimates ok=%dx%d over unadjusted=%d fitted=%dx%d %d bytes",
		okRes.Width, okRes.Height, overRes.UnadjustedByteSize, overRes.Width, overRes.Height, overRes.ByteSize)
}
