package usecase

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"vrchat-tweaker/internal/domain/media"
)

func TestNormalizeGalleryAnimationOptions_defaultsAndRejects(t *testing.T) {
	got, err := NormalizeGalleryAnimationOptions(GalleryAnimationOptions{})
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if got.FrameIntervalMs != 200 || got.MaxLongEdge != 720 {
		t.Fatalf("defaults = %+v", got)
	}

	on, err := NormalizeGalleryAnimationOptions(GalleryAnimationOptions{Loop: true})
	if err != nil {
		t.Fatal(err)
	}
	if !on.Loop {
		t.Fatal("explicit loop on should be preserved")
	}

	if _, err := NormalizeGalleryAnimationOptions(GalleryAnimationOptions{FrameIntervalMs: 150, Loop: true, MaxLongEdge: 720}); err == nil {
		t.Fatal("expected invalid interval to fail")
	}
	if _, err := NormalizeGalleryAnimationOptions(GalleryAnimationOptions{FrameIntervalMs: 200, Loop: true, MaxLongEdge: 999}); err == nil {
		t.Fatal("expected invalid long edge to fail")
	}
}

func TestEncodeGalleryAnimationGIF_requiresTwoFrames(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.png")
	if err := writeSolidPNG(p, 32, 24, color.RGBA{R: 200, A: 255}); err != nil {
		t.Fatal(err)
	}
	_, _, err := EncodeGalleryAnimationGIF(context.Background(), []string{p}, GalleryAnimationOptions{FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480})
	if err == nil {
		t.Fatal("expected min-frame validation error")
	}
}

func TestEncodeGalleryAnimationGIF_rejectsTooManyFrames(t *testing.T) {
	dir := t.TempDir()
	paths := make([]string, GalleryAnimationMaxFrames+1)
	for i := range paths {
		paths[i] = filepath.Join(dir, "f.png")
	}
	if err := writeSolidPNG(paths[0], 16, 16, color.RGBA{G: 180, A: 255}); err != nil {
		t.Fatal(err)
	}
	_, _, err := EncodeGalleryAnimationGIF(context.Background(), paths, GalleryAnimationOptions{FrameIntervalMs: 100, Loop: true, MaxLongEdge: 480})
	if err == nil {
		t.Fatal("expected max-frame validation error")
	}
}

func TestEncodeGalleryAnimationGIF_mixedSizesIntervalAndLoop(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "wide.png")
	p2 := filepath.Join(dir, "tall.png")
	if err := writeSolidPNG(p1, 80, 40, color.RGBA{R: 220, G: 20, B: 20, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 30, 90, color.RGBA{R: 20, G: 20, B: 220, A: 255}); err != nil {
		t.Fatal(err)
	}

	data, res, err := EncodeGalleryAnimationGIF(context.Background(), []string{p1, p2}, GalleryAnimationOptions{
		FrameIntervalMs: 500,
		Loop:            true,
		MaxLongEdge:     480,
	})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if res.Width != 480 || res.Height != 240 {
		t.Fatalf("canvas = %dx%d, want 480x240 (first-frame aspect, long edge 480)", res.Width, res.Height)
	}
	if res.ByteSize != int64(len(data)) {
		t.Fatalf("ByteSize %d != len %d", res.ByteSize, len(data))
	}
	if res.FrameCount != 2 {
		t.Fatalf("FrameCount = %d", res.FrameCount)
	}

	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("DecodeAll: %v", err)
	}
	if len(g.Image) != 2 {
		t.Fatalf("frames = %d", len(g.Image))
	}
	if g.Delay[0] != 50 || g.Delay[1] != 50 {
		t.Fatalf("delay = %v, want 50 (500ms)", g.Delay)
	}
	if g.LoopCount != 0 {
		t.Fatalf("LoopCount = %d, want 0 (infinite)", g.LoopCount)
	}
	if g.Config.Width != 480 || g.Config.Height != 240 {
		t.Fatalf("gif config %dx%d", g.Config.Width, g.Config.Height)
	}

	dataOnce, _, err := EncodeGalleryAnimationGIF(context.Background(), []string{p1, p2}, GalleryAnimationOptions{
		FrameIntervalMs: 100,
		Loop:            false,
		MaxLongEdge:     480,
	})
	if err != nil {
		t.Fatalf("encode once: %v", err)
	}
	gOnce, err := gif.DecodeAll(bytes.NewReader(dataOnce))
	if err != nil {
		t.Fatal(err)
	}
	if gOnce.Delay[0] != 10 {
		t.Fatalf("100ms delay = %d, want 10", gOnce.Delay[0])
	}
	if gOnce.LoopCount != -1 {
		t.Fatalf("LoopCount = %d, want -1 (play once)", gOnce.LoopCount)
	}
}

func TestSampleAnimationColors_streamedFramesMatchBatch(t *testing.T) {
	frameA := image.NewRGBA(image.Rect(0, 0, 6, 4))
	frameB := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			frameA.SetRGBA(x, y, color.RGBA{R: uint8(x * 20), G: uint8(y * 30), B: 40, A: 255})
		}
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			frameB.SetRGBA(x, y, color.RGBA{R: 10, G: uint8(x * 15), B: uint8(y * 25), A: 255})
		}
	}
	frames := []*image.RGBA{frameA, frameB}
	batch := sampleAnimationColors(frames, 12)
	streamed := make([]color.RGBA, 0, 12)
	per := 12 / len(frames)
	for _, fr := range frames {
		streamed = appendAnimationFrameSamples(streamed, fr, per, 12)
	}
	if len(batch) != len(streamed) {
		t.Fatalf("sample count batch=%d streamed=%d", len(batch), len(streamed))
	}
	for i := range batch {
		if batch[i] != streamed[i] {
			t.Fatalf("sample %d batch=%v streamed=%v", i, batch[i], streamed[i])
		}
	}
}

func TestEstimateGalleryAnimation_matchesEncodeSize(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	p2 := filepath.Join(dir, "b.png")
	if err := writeSolidPNG(p1, 40, 40, color.RGBA{R: 10, G: 200, B: 10, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 40, 40, color.RGBA{R: 10, G: 10, B: 200, A: 255}); err != nil {
		t.Fatal(err)
	}
	opts := GalleryAnimationOptions{FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480}
	est, err := EstimateGalleryAnimation(context.Background(), []string{p1, p2}, opts)
	if err != nil {
		t.Fatal(err)
	}
	data, enc, err := EncodeGalleryAnimationGIF(context.Background(), []string{p1, p2}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if est.ByteSize != int64(len(data)) || enc.ByteSize != est.ByteSize {
		t.Fatalf("estimate %d encode %d len %d", est.ByteSize, enc.ByteSize, len(data))
	}
	if est.ExceedsXLimit != (est.ByteSize > XAnimationGIFTargetBytes) {
		t.Fatalf("ExceedsXLimit mismatch")
	}
}

func TestCreateGalleryAnimation_savesAndIngests(t *testing.T) {
	root := t.TempDir()
	p1 := filepath.Join(root, "shot1.png")
	p2 := filepath.Join(root, "shot2.png")
	if err := writeSolidPNG(p1, 48, 32, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 48, 32, color.RGBA{B: 255, A: 255}); err != nil {
		t.Fatal(err)
	}

	repo := newMockScreenshotRepo()
	uc := NewMediaUseCase(repo, nil, nil)
	ctx := context.Background()
	s1, _, err := uc.IngestScreenshotFile(ctx, p1)
	if err != nil || s1 == nil {
		t.Fatalf("ingest 1: %v", err)
	}
	s2, _, err := uc.IngestScreenshotFile(ctx, p2)
	if err != nil || s2 == nil {
		t.Fatalf("ingest 2: %v", err)
	}

	created, res, err := uc.CreateGalleryAnimation(ctx, []string{p1, p2}, root, GalleryAnimationOptions{
		FrameIntervalMs: 200,
		Loop:            true,
		MaxLongEdge:     480,
	})
	if err != nil {
		t.Fatalf("CreateGalleryAnimation: %v", err)
	}
	if created == nil || created.ID == "" {
		t.Fatal("expected ingested screenshot")
	}
	if !strings.HasSuffix(strings.ToLower(created.FilePath), ".gif") {
		t.Fatalf("path = %s", created.FilePath)
	}
	if !strings.Contains(created.FilePath, GalleryExportSubdir) {
		t.Fatalf("expected save under %s, got %s", GalleryExportSubdir, created.FilePath)
	}
	if res.OutputPath != created.FilePath {
		t.Fatalf("result path %s != row %s", res.OutputPath, created.FilePath)
	}
	if _, statErr := os.Stat(created.FilePath); statErr != nil {
		t.Fatalf("gif missing: %v", statErr)
	}

	got, err := uc.GetScreenshot(ctx, created.ID)
	if err != nil || got == nil {
		t.Fatalf("GetScreenshot: %v", err)
	}
	thumb, err := uc.ScreenshotThumbnailDataURL(ctx, created.ID)
	if err != nil {
		t.Fatalf("thumbnail: %v", err)
	}
	if !strings.HasPrefix(thumb, "data:image/jpeg;base64,") {
		t.Fatalf("thumbnail should be still jpeg, got %q", thumb[:min(32, len(thumb))])
	}
	play, err := uc.ScreenshotPlaybackDataURL(ctx, created.ID)
	if err != nil {
		t.Fatalf("playback: %v", err)
	}
	if !strings.HasPrefix(play, "data:image/gif;base64,") {
		t.Fatalf("playback should be gif data url, got %q", play[:min(32, len(play))])
	}
}

func TestFitAnimationFrame_letterboxesOntoCanvas(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 20, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 20; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 200, G: 10, B: 10, A: 255})
		}
	}
	dst := fitAnimationFrame(src, 40, 40)
	if dst.Bounds().Dx() != 40 || dst.Bounds().Dy() != 40 {
		t.Fatalf("canvas = %v", dst.Bounds())
	}
	if dst.RGBAAt(0, 20) != (color.RGBA{A: 255}) && dst.RGBAAt(0, 20) != (color.RGBA{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("left letterbox = %#v, want black", dst.RGBAAt(0, 20))
	}
	center := dst.RGBAAt(20, 20)
	if center.R < 150 {
		t.Fatalf("center pixel = %#v, want source red", center)
	}
}

func TestCreateGalleryAnimation_rejectsPathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	p1 := filepath.Join(outside, "a.png")
	p2 := filepath.Join(outside, "b.png")
	if err := writeSolidPNG(p1, 16, 16, color.RGBA{A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 16, 16, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	_, _, err := uc.CreateGalleryAnimation(context.Background(), []string{p1, p2}, root, GalleryAnimationOptions{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	})
	if err == nil {
		t.Fatal("expected out-of-root paths to be rejected")
	}
}

func TestCreateGalleryAnimation_rejectsCaseMismatchedSiblingOnCaseSensitiveFS(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows gallery scope matching is case-insensitive")
	}
	parent := t.TempDir()
	root := filepath.Join(parent, "VRChat")
	sibling := filepath.Join(parent, "vrchat")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	p1 := filepath.Join(sibling, "a.png")
	p2 := filepath.Join(sibling, "b.png")
	if err := writeSolidPNG(p1, 16, 16, color.RGBA{A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 16, 16, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	_, _, err := uc.CreateGalleryAnimation(context.Background(), []string{p1, p2}, root, GalleryAnimationOptions{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	})
	if err == nil {
		t.Fatal("expected case-mismatched sibling directory to be rejected")
	}
}

func TestMediaUseCase_IngestScreenshotFile_GIF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "anim.gif")
	if err := writeTinyGIF(path); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(newMockScreenshotRepo(), nil, nil)
	s, created, err := uc.IngestScreenshotFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !created || s == nil {
		t.Fatal("gif should be ingested")
	}
}

func TestEncodeGalleryAnimationGIF_respectsCanceledContext(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	p2 := filepath.Join(dir, "b.png")
	if err := writeSolidPNG(p1, 16, 16, color.RGBA{A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 16, 16, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err := EncodeGalleryAnimationGIF(ctx, []string{p1, p2}, GalleryAnimationOptions{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	})
	if err == nil {
		t.Fatal("expected canceled context to stop encoding")
	}
}

func TestEncodeGalleryAnimationGIF_stopsWhenCanceledDuringEncodeAll(t *testing.T) {
	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.png")
	p2 := filepath.Join(dir, "b.png")
	if err := writeSolidPNG(p1, 240, 180, color.RGBA{R: 40, G: 80, B: 120, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeSolidPNG(p2, 240, 180, color.RGBA{R: 200, G: 40, B: 40, A: 255}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &cancelOnFirstWrite{cancel: cancel}
	_, err := encodeGalleryAnimationGIF(ctx, []string{p1, p2}, GalleryAnimationOptions{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	}, w)
	if err == nil {
		t.Fatal("expected cancel during gif.EncodeAll to stop encoding")
	}
}

type cancelOnFirstWrite struct {
	cancel context.CancelFunc
	writes int
}

func (w *cancelOnFirstWrite) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == 1 {
		w.cancel()
	}
	return len(p), nil
}

func TestGalleryAnimationPlaybackGIFDataURLMaxBytes_coversEncoderMax(t *testing.T) {
	if galleryAnimationPlaybackGIFDataURLMaxBytes < 64<<20 {
		t.Fatalf("playback cap = %d, want at least 64MiB", galleryAnimationPlaybackGIFDataURLMaxBytes)
	}
}

func TestXAnimationGIFTargetBytes_usesDecimalMegabytes(t *testing.T) {
	if XAnimationGIFTargetBytes != 15_000_000 {
		t.Fatalf("XAnimationGIFTargetBytes = %d, want 15000000", XAnimationGIFTargetBytes)
	}
}

func writeSolidPNG(path string, w, h int, c color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeTinyGIF(path string) error {
	pal := color.Palette{color.RGBA{A: 255}, color.RGBA{R: 255, A: 255}}
	img := image.NewPaletted(image.Rect(0, 0, 8, 8), pal)
	g := &gif.GIF{
		Image: []*image.Paletted{img, img},
		Delay: []int{10, 10},
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, g)
}

func TestGalleryAnimationDelayCentiseconds(t *testing.T) {
	if GalleryAnimationDelayCs(100) != 10 || GalleryAnimationDelayCs(1000) != 100 {
		t.Fatal("delay conversion")
	}
}

func TestScreenshotPlaybackDataURL_fallsBackWhenGIFExceedsDataURLCap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.gif")
	if err := writeTinyGIF(path); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if truncErr := f.Truncate(galleryAnimationPlaybackGIFDataURLMaxBytes + 1); truncErr != nil {
		_ = f.Close()
		t.Fatal(truncErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "gif-large", FilePath: path, TakenAt: timePtr(time.Now())}
	if saveErr := repo.Save(context.Background(), s); saveErr != nil {
		t.Fatal(saveErr)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	play, err := uc.ScreenshotPlaybackDataURL(context.Background(), "gif-large")
	if err == nil && strings.HasPrefix(play, "data:image/gif;base64,") {
		t.Fatal("GIF over the data URL cap should not be inlined as image/gif")
	}
}

func TestScreenshotThumbnail_GIFLargerThanStillSourceLimitIsNotRejectedAsTooLarge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.gif")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if truncErr := f.Truncate(galleryAnimationMaxSource + 1); truncErr != nil {
		_ = f.Close()
		t.Fatal(truncErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "gif-large-thumb", FilePath: path, TakenAt: timePtr(time.Now())}
	if saveErr := repo.Save(context.Background(), s); saveErr != nil {
		t.Fatal(saveErr)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	_, err = uc.ScreenshotThumbnailDataURL(context.Background(), "gif-large-thumb")
	if err == nil {
		t.Fatal("expected dummy oversized GIF thumbnail decode to fail")
	}
	if strings.Contains(err.Error(), "too large") {
		t.Fatalf("GIF thumbnail should use the playback size limit, got %v", err)
	}
}

func TestScreenshotPlaybackDataURL_stillUsesJPEGPreview(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "still.png")
	if err := writeSolidPNG(path, 20, 20, color.RGBA{G: 90, A: 255}); err != nil {
		t.Fatal(err)
	}
	repo := newMockScreenshotRepo()
	s := &media.Screenshot{ID: "still-1", FilePath: path, TakenAt: timePtr(time.Now())}
	if err := repo.Save(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	uc := NewMediaUseCase(repo, nil, nil)
	play, err := uc.ScreenshotPlaybackDataURL(context.Background(), "still-1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(play, "data:image/jpeg;base64,") {
		t.Fatalf("still playback = %q", play[:min(40, len(play))])
	}
}
