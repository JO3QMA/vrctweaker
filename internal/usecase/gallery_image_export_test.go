package usecase

import (
	"bytes"
	"errors"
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

func TestExportGalleryImage_RemovesReservedFileOnWriteFailure(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "shot.jpg")
	galleryWriteTestJPEG(t, src, 640, 480)

	origRename := galleryExportRename
	t.Cleanup(func() { galleryExportRename = origRename })
	galleryExportRename = func(oldpath, newpath string) error {
		return errors.New("forced rename failure")
	}

	_, err := ExportGalleryImage(src, GalleryExportOptions{
		Format:         "jpeg",
		MaxLongEdge:    640,
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err == nil {
		t.Fatal("expected write failure")
	}

	exportDir := filepath.Join(dir, GalleryExportSubdir)
	entries, readErr := os.ReadDir(exportDir)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return
		}
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("expected no leftover export files, got %v", names)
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

func TestValidateGalleryExportedOutputPath_requiresExportSubdir(t *testing.T) {
	dir := t.TempDir()
	ok := filepath.Join(dir, GalleryExportSubdir, "shot_export.jpg")
	if err := ValidateGalleryExportedOutputPath(ok); err != nil {
		t.Fatalf("expected ok for export path: %v", err)
	}
	bad := filepath.Join(dir, "shot_export.jpg")
	err := ValidateGalleryExportedOutputPath(bad)
	if err == nil {
		t.Fatal("expected error for path outside export subdir")
	}
	if !errors.Is(err, ErrGalleryExportPathNotInExportDir) {
		t.Fatalf("expected ErrGalleryExportPathNotInExportDir, got %v", err)
	}
	if err := ValidateGalleryExportedOutputPath(""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestResolveExportOutputDir_rejectsCustomOverride(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "shot.jpg")
	galleryWriteTestJPEG(t, src, 100, 100)
	_, err := resolveExportOutputDir(src, "/tmp/evil")
	if err == nil {
		t.Fatal("expected unsupported override error")
	}
}

func TestExportGalleryImage_FormatPNGUsesPngExtension(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "shot.jpg")
	galleryWriteTestJPEG(t, src, 640, 480)
	res, err := ExportGalleryImage(src, GalleryExportOptions{
		Format:         "PNG",
		MaxLongEdge:    640,
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.ToLower(res.OutputPath), ".png") {
		t.Fatalf("expected .png path, got %q", res.OutputPath)
	}
}

func TestEstimateGalleryExport_respectsExplicitLowMaxLongEdge(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "wide.jpg")
	galleryWriteTestJPEG(t, src, 2000, 1000)
	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "jpeg",
		MaxLongEdge:    320,
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	long := res.Width
	if res.Height > long {
		long = res.Height
	}
	if long > 320 {
		t.Fatalf("expected long edge <= 320, got %dx%d", res.Width, res.Height)
	}
}

func longEdgeOfGalleryResult(w, h int) int {
	if h > w {
		return h
	}
	return w
}

func TestEstimateGalleryExport_autoModeDoesNotStepBelowMinLongEdgeWithUserMax(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "huge.jpg")
	// Large noisy JPEG so AutoMode must step down long edge from user MaxLongEdge.
	galleryWriteNoisyJPEG(t, src, 4000, 2250)
	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "jpeg",
		MaxLongEdge:    3840,
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	long := longEdgeOfGalleryResult(res.Width, res.Height)
	if long < minExportLongEdge {
		t.Fatalf("expected long edge >= %d after auto step-down, got %dx%d", minExportLongEdge, res.Width, res.Height)
	}
	if res.ByteSize > XExportTargetBytes {
		t.Fatalf("byte size %d exceeds target", res.ByteSize)
	}
}

func TestEstimateGalleryExport_autoModeErrorsWhenTargetUnreachableAtMinLongEdge(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "huge.jpg")
	galleryWriteNoisyJPEG(t, src, 4000, 2250)
	_, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "jpeg",
		MaxLongEdge:    400,
		TargetMaxBytes: 1000,
		AutoMode:       true,
	})
	if err == nil {
		t.Fatal("expected error when target cannot be met without stepping below min long edge")
	}
}

func TestEstimateGalleryExport_pngAutoUnadjustedUsesPngEncoder(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "shot.jpg")
	galleryWriteTestJPEG(t, src, 640, 480)
	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "png",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.UnadjustedByteSize <= 0 {
		t.Fatal("expected unadjusted PNG byte size")
	}
}

func TestEstimateGalleryExport_pngAutoUnderTargetSingleEncode(t *testing.T) {
	real := galleryPNGEncode
	var calls int
	galleryPNGEncode = func(img image.Image) ([]byte, int, error) {
		calls++
		return real(img)
	}
	t.Cleanup(func() { galleryPNGEncode = real })

	dir := t.TempDir()
	src := filepath.Join(dir, "shot.jpg")
	galleryWriteTestJPEG(t, src, 640, 480)
	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "png",
		TargetMaxBytes: XExportTargetBytes,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ByteSize != res.UnadjustedByteSize {
		t.Fatalf("byte size %d != unadjusted %d", res.ByteSize, res.UnadjustedByteSize)
	}
	if calls != 1 {
		t.Fatalf("expected 1 PNG encode for under-target auto estimate, got %d", calls)
	}
}

func TestEstimateGalleryExport_pngAutoOverTargetReusesNominalAtFirstEdge(t *testing.T) {
	real := galleryPNGEncode
	var calls int
	galleryPNGEncode = func(img image.Image) ([]byte, int, error) {
		calls++
		return real(img)
	}
	t.Cleanup(func() { galleryPNGEncode = real })

	dir := t.TempDir()
	src := filepath.Join(dir, "big.jpg")
	galleryWriteNoisyJPEG(t, src, 3200, 1800)
	const tightTarget = 500_000
	res, err := EstimateGalleryExport(src, GalleryExportOptions{
		Format:         "png",
		MaxLongEdge:    3200,
		TargetMaxBytes: tightTarget,
		AutoMode:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ByteSize > tightTarget {
		t.Fatalf("byte size %d exceeds target", res.ByteSize)
	}
	if res.UnadjustedByteSize <= tightTarget {
		t.Fatal("expected unadjusted above target")
	}
	if res.ByteSize >= res.UnadjustedByteSize {
		t.Fatal("expected fitted size below unadjusted")
	}
	imgFile, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	decoded, _, err := image.Decode(imgFile)
	_ = imgFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	wantEncodes := countPNGAutoLoopEncodes(decoded, 3200, tightTarget)
	if wantEncodes < 2 {
		t.Fatalf("sanity: expected loop encodes >= 2, got %d", wantEncodes)
	}
	if calls != wantEncodes {
		t.Fatalf("expected %d PNG encodes (nominal reused at first edge), got %d", wantEncodes, calls)
	}
}

func countPNGAutoLoopEncodes(img image.Image, startEdge int, target int64) int {
	edge := startEdge
	loopMin := minExportLongEdge
	explicitLongEdgeBelowMin := startEdge > 0 && startEdge < minExportLongEdge
	n := 0
	for edge >= loopMin || (explicitLongEdgeBelowMin && edge >= startEdge) {
		scaled := resizeMaxLongEdge(img, edge)
		data, _, err := encodePNG(scaled)
		if err != nil {
			break
		}
		n++
		if int64(len(data)) <= target {
			return n
		}
		next := int(float64(edge) * 0.85)
		if next >= edge {
			next = edge - 1
		}
		edge = next
	}
	return n
}

func TestValidateGalleryExportDimensions_8KCap(t *testing.T) {
	cases := []struct {
		w, h int
		ok   bool
	}{
		{7680, 4320, true},
		{4320, 7680, true},
		{7681, 4320, false},
		{8000, 8000, false},
	}
	for _, tc := range cases {
		err := validateGalleryExportDimensions(tc.w, tc.h)
		if tc.ok && err != nil {
			t.Fatalf("%dx%d: expected ok, got %v", tc.w, tc.h, err)
		}
		if !tc.ok {
			if err == nil {
				t.Fatalf("%dx%d: expected error", tc.w, tc.h)
			}
			if !errors.Is(err, ErrGalleryExportDimensionsTooLarge) {
				t.Fatalf("%dx%d: expected sentinel, got %v", tc.w, tc.h, err)
			}
		}
	}
}

func TestImageFileDimensions_rejectsOver8KCap(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "over8k.jpg")
	galleryWriteTestJPEG(t, src, 7681, 4320)
	_, _, err := ImageFileDimensions(src)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrGalleryExportDimensionsTooLarge) {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestEstimateGalleryExport_rejectsOver8KCapOnDecode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "over8k-est.jpg")
	galleryWriteTestJPEG(t, src, 7681, 4320)
	_, err := EstimateGalleryExport(src, GalleryExportOptions{Format: "jpeg"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrGalleryExportDimensionsTooLarge) {
		t.Fatalf("unexpected: %v", err)
	}
}
