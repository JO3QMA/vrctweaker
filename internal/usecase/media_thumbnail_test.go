package usecase

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/media"
)

func TestMediaUseCase_ScreenshotThumbnailDataURL_OK(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "shot.png")
	if err := writeTestPNG(imgPath, 80, 60); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}

	repo := newMockScreenshotRepo()
	s := &media.Screenshot{
		ID:       "thumb-id-1",
		FilePath: imgPath,
	}
	if err := repo.Save(context.Background(), s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	if err := uc.EnsureScreenshotThumbnail(ctx, "thumb-id-1"); err != nil {
		t.Fatalf("EnsureScreenshotThumbnail: %v", err)
	}
	dataURL, err := uc.ScreenshotThumbnailDataURL(ctx, "thumb-id-1")
	if err != nil {
		t.Fatalf("ScreenshotThumbnailDataURL: %v", err)
	}
	if !strings.HasPrefix(dataURL, "data:image/jpeg;base64,") {
		t.Fatalf("want data:image/jpeg;base64, prefix, got prefix %q", dataURL[:min(40, len(dataURL))])
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_CacheSecondCallNoUpsert(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "shot.png")
	if err := writeTestPNG(imgPath, 80, 60); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}

	repo := newMockScreenshotRepo()
	s := &media.Screenshot{
		ID:       "thumb-cache-1",
		FilePath: imgPath,
	}
	if err := repo.Save(context.Background(), s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	if err := uc.EnsureScreenshotThumbnail(ctx, "thumb-cache-1"); err != nil {
		t.Fatalf("EnsureScreenshotThumbnail: %v", err)
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("after ensure thumbUpsertCnt = %d, want 1", repo.thumbUpsertCnt)
	}
	if _, err := uc.ScreenshotThumbnailDataURL(ctx, "thumb-cache-1"); err != nil {
		t.Fatalf("first ScreenshotThumbnailDataURL: %v", err)
	}
	if _, err := uc.ScreenshotThumbnailDataURL(ctx, "thumb-cache-1"); err != nil {
		t.Fatalf("second ScreenshotThumbnailDataURL: %v", err)
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("after two DataURL calls thumbUpsertCnt = %d, want 1 (cache hit, no second upsert)", repo.thumbUpsertCnt)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_EnsuresWhenNotCached(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "shot.png")
	if err := writeTestPNG(imgPath, 40, 30); err != nil {
		t.Fatalf("writeTestPNG: %v", err)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "lazy-thumb", FilePath: imgPath}
	if err := repo.Save(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()
	dataURL, err := uc.ScreenshotThumbnailDataURL(ctx, "lazy-thumb")
	if err != nil {
		t.Fatalf("ScreenshotThumbnailDataURL: %v", err)
	}
	if !strings.HasPrefix(dataURL, "data:image/jpeg;base64,") {
		t.Fatalf("want jpeg data URL, got prefix %q", dataURL[:min(40, len(dataURL))])
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("thumbUpsertCnt = %d, want 1 after lazy ensure", repo.thumbUpsertCnt)
	}
	if _, err := uc.ScreenshotThumbnailDataURL(ctx, "lazy-thumb"); err != nil {
		t.Fatalf("second ScreenshotThumbnailDataURL: %v", err)
	}
	if repo.thumbUpsertCnt != 1 {
		t.Fatalf("thumbUpsertCnt = %d, want 1 after second call (cached)", repo.thumbUpsertCnt)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_NotFound(t *testing.T) {
	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()

	_, err := uc.ScreenshotThumbnailDataURL(ctx, "missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, errScreenshotNotFound) {
		t.Fatalf("want errScreenshotNotFound, got %v", err)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_EmptyID(t *testing.T) {
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	_, err := uc.ScreenshotThumbnailDataURL(context.Background(), "  ")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_UnsupportedExt(t *testing.T) {
	dir := t.TempDir()
	badPath := filepath.Join(dir, "x.webp")
	if err := os.WriteFile(badPath, []byte("RIFF"), 0644); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "g1", FilePath: badPath}
	_ = repo.Save(context.Background(), s)
	uc := NewMediaUseCase(repo, nil, nil)
	_, err := uc.ScreenshotThumbnailDataURL(context.Background(), "g1")
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("want unsupported extension error, got %v", err)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_rejectsOversizedGIFDimensions(t *testing.T) {
	dir := t.TempDir()
	gifPath := filepath.Join(dir, "huge.gif")
	if err := writeTinyGIF(gifPath); err != nil {
		t.Fatal(err)
	}
	raw, readErr := os.ReadFile(gifPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(raw) < 10 {
		t.Fatal("tiny gif is too short")
	}
	raw[6], raw[7] = 0x88, 0x23 // 9096
	raw[8], raw[9] = 0x88, 0x23
	if writeErr := os.WriteFile(gifPath, raw, 0o644); writeErr != nil {
		t.Fatal(writeErr)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "gif-huge", FilePath: gifPath}
	if saveErr := repo.Save(context.Background(), s); saveErr != nil {
		t.Fatal(saveErr)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	_, err := uc.ScreenshotThumbnailDataURL(context.Background(), "gif-huge")
	if !errors.Is(err, ErrGalleryExportDimensionsTooLarge) {
		t.Fatalf("oversized GIF dimensions error = %v", err)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_GIFStillFrame(t *testing.T) {
	dir := t.TempDir()
	gifPath := filepath.Join(dir, "anim.gif")
	if err := writeTinyGIF(gifPath); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "gif-thumb", FilePath: gifPath}
	if err := repo.Save(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	dataURL, err := uc.ScreenshotThumbnailDataURL(context.Background(), "gif-thumb")
	if err != nil {
		t.Fatalf("ScreenshotThumbnailDataURL: %v", err)
	}
	if !strings.HasPrefix(dataURL, "data:image/jpeg;base64,") {
		t.Fatalf("gif thumbnail should be still jpeg, got %q", dataURL[:min(40, len(dataURL))])
	}
}

func TestResizeScreenshotThumb_scalesLargeImage(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "large.png")
	if err := writeTestPNG(imgPath, 800, 600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	out := resizeScreenshotThumb(img)
	b := out.Bounds()
	if b.Dx() > screenshotThumbMaxEdge || b.Dy() > screenshotThumbMaxEdge {
		t.Fatalf("thumb too large: %dx%d", b.Dx(), b.Dy())
	}
	if b.Dx() != screenshotThumbMaxEdge {
		t.Fatalf("width = %d, want %d", b.Dx(), screenshotThumbMaxEdge)
	}
}

func TestResizeScreenshotThumb_scalesTallImage(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "tall.png")
	if err := writeTestPNG(imgPath, 600, 800); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	out := resizeScreenshotThumb(img)
	b := out.Bounds()
	if b.Dy() != screenshotThumbMaxEdge {
		t.Fatalf("height = %d, want %d", b.Dy(), screenshotThumbMaxEdge)
	}
}

func TestScreenshotThumbnailMaxSourceBytes_dependsOnGIFPath(t *testing.T) {
	if got := screenshotThumbnailMaxSourceBytes("/gallery/shot.gif"); got != screenshotGIFMaxSourceBytes {
		t.Fatalf("gif path cap = %d, want %d", got, screenshotGIFMaxSourceBytes)
	}
	if got := screenshotThumbnailMaxSourceBytes("/gallery/shot.GIF"); got != screenshotGIFMaxSourceBytes {
		t.Fatalf("GIF path cap = %d, want %d", got, screenshotGIFMaxSourceBytes)
	}
	if got := screenshotThumbnailMaxSourceBytes("/gallery/shot.png"); got != screenshotMaxSourceBytes {
		t.Fatalf("png path cap = %d, want %d", got, screenshotMaxSourceBytes)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_rejectsOversizedPNG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if truncErr := f.Truncate(int64(screenshotMaxSourceBytes) + 1); truncErr != nil {
		_ = f.Close()
		t.Fatal(truncErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "png-huge", FilePath: path}
	if saveErr := repo.Save(context.Background(), s); saveErr != nil {
		t.Fatal(saveErr)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	_, err = uc.ScreenshotThumbnailDataURL(context.Background(), "png-huge")
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversized PNG error = %v, want too large", err)
	}
}

func TestMediaUseCase_ScreenshotThumbnailDataURL_rejectsOversizedGIFFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge.gif")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if truncErr := f.Truncate(int64(screenshotGIFMaxSourceBytes) + 1); truncErr != nil {
		_ = f.Close()
		t.Fatal(truncErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "gif-file-huge", FilePath: path}
	if saveErr := repo.Save(context.Background(), s); saveErr != nil {
		t.Fatal(saveErr)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	_, err = uc.ScreenshotThumbnailDataURL(context.Background(), "gif-file-huge")
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversized GIF file error = %v, want too large", err)
	}
}

func TestResizeScreenshotThumb_keepsSmallImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 80))
	out := resizeScreenshotThumb(img)
	if out != img {
		t.Fatal("small image should be returned unchanged")
	}
}

func writeTestPNG(path string, w, h int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 3), G: uint8(y * 3), B: 100, A: 255})
		}
	}
	return png.Encode(f, img)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
