package usecase

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func galleryWriteNoisyJPEG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*y + x) % 256),
				G: uint8((x + y*3) % 256),
				B: uint8((x ^ y) % 256),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
}

func galleryWriteTestJPEG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
}

func galleryWriteTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestExportGalleryImage_FitsTargetAndNeverTouchesSource(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "shot.png")
	galleryWriteTestPNG(t, src, 3200, 1800)

	before, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}

	res, err := ExportGalleryImage(src, GalleryExportOptions{
		MaxLongEdge:    1920,
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ByteSize > XExportTargetBytes {
		t.Fatalf("byte size %d exceeds target %d", res.ByteSize, XExportTargetBytes)
	}
	if res.OutputPath == "" {
		t.Fatal("expected output path")
	}
	if _, statErr := os.Stat(res.OutputPath); statErr != nil {
		t.Fatalf("output missing: %v", statErr)
	}
	after, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Fatal("source file was modified")
	}
}

func TestExportGalleryImage_CropBoundsValidation(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "small.jpg")
	galleryWriteTestJPEG(t, src, 100, 80)

	_, err := ExportGalleryImage(src, GalleryExportOptions{
		Crop:           &ImageCropRect{X: 0, Y: 0, W: 200, H: 80},
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err == nil {
		t.Fatal("expected crop bounds error")
	}
}

func TestUniqueExportPath_CollisionNaming(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "shot_export.jpg")
	if err := os.WriteFile(base, []byte{1}, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := uniqueExportPath(dir, "shot_export", ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	if p == base {
		t.Fatal("expected different path on collision")
	}
	if filepath.Base(p) != "shot_export_1.jpg" {
		t.Fatalf("got %q", filepath.Base(p))
	}
}

func TestJpegBinarySearch_UnderTarget(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	data, q, err := jpegBinarySearch(img, 200_000, 95, 60)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(data)) > 200_000 {
		t.Fatalf("size %d over 200k", len(data))
	}
	if q < 60 || q > 95 {
		t.Fatalf("quality %d out of range", q)
	}
}

func TestEstimateGalleryExport_NoWrite(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "est.jpg")
	galleryWriteTestJPEG(t, src, 640, 480)

	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		MaxLongEdge:    1280,
		Format:         "jpeg",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.OutputPath != "" {
		t.Fatal("estimate should not set output path")
	}
	if res.ByteSize <= 0 {
		t.Fatal("expected positive byte size")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected only source file, got %d entries", len(entries))
	}
}

func TestEstimateGalleryExport_rejectsExcessivePixelCount(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "huge.png")
	galleryWriteTestPNG(t, src, 8000, 7000)
	_, err := EstimateGalleryExport(src, GalleryExportOptions{Format: "jpeg"})
	if err == nil {
		t.Fatal("expected dimensions error")
	}
	if !strings.Contains(err.Error(), "dimensions too large") {
		t.Fatalf("unexpected: %v", err)
	}
}
