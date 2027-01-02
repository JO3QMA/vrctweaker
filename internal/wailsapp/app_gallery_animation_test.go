package wailsapp

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/domain/media"
)

func TestCreateGalleryAnimation_cancelsInFlightEstimate(t *testing.T) {
	a, galleryRoot, repo := newTestGalleryScopeApp(t)
	in1 := filepath.Join(galleryRoot, "a.png")
	in2 := filepath.Join(galleryRoot, "b.png")
	if err := writeScopePNG(in1, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeScopePNG(in2, color.RGBA{B: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "in1", FilePath: in1}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "in2", FilePath: in2}); err != nil {
		t.Fatal(err)
	}
	canceled := false
	a.galleryAnimEstimateCancel = func() { canceled = true }
	if _, err := a.CreateGalleryAnimation([]string{"in1", "in2"}, GalleryAnimationOptionsDTO{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	}); err != nil {
		t.Fatalf("CreateGalleryAnimation: %v", err)
	}
	if !canceled {
		t.Fatal("CreateGalleryAnimation should cancel an in-flight estimate")
	}
}

func TestCreateGalleryAnimation_rejectsOutOfScopeIDs(t *testing.T) {
	a, galleryRoot, repo := newTestGalleryScopeApp(t)

	in1 := filepath.Join(galleryRoot, "a.png")
	in2 := filepath.Join(galleryRoot, "b.png")
	if err := writeScopePNG(in1, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := writeScopePNG(in2, color.RGBA{B: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "in1", FilePath: in1}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "in2", FilePath: in2}); err != nil {
		t.Fatal(err)
	}

	outside := filepath.Join(t.TempDir(), "secret.png")
	if err := writeScopePNG(outside, color.RGBA{G: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "out", FilePath: outside}); err != nil {
		t.Fatal(err)
	}

	_, err := a.CreateGalleryAnimation([]string{"in1", "out"}, GalleryAnimationOptionsDTO{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	})
	if err == nil {
		t.Fatal("expected out-of-scope frame id to be rejected")
	}

	res, err := a.CreateGalleryAnimation([]string{"in1", "in2"}, GalleryAnimationOptionsDTO{
		FrameIntervalMs: 200, Loop: true, MaxLongEdge: 480,
	})
	if err != nil {
		t.Fatalf("CreateGalleryAnimation: %v", err)
	}
	if res == nil || res.Screenshot == nil || res.ByteSize <= 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
	got, err := a.GetScreenshot(res.Screenshot.ID)
	if err != nil || got == nil {
		t.Fatalf("GetScreenshot: %v", err)
	}
	play, err := a.ScreenshotPlaybackDataURL(got.ID)
	if err != nil {
		t.Fatalf("playback: %v", err)
	}
	if play == "" {
		t.Fatal("expected playback data url")
	}
}

func writeScopePNG(path string, c color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, 24, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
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
