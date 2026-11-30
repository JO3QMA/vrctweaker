package usecase

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func cropRectForRatio(sourceW, sourceH int, ratio string) *ImageCropRect {
	w, h := sourceW, sourceH
	var cropW, cropH int
	switch ratio {
	case "1:1":
		cropH = h
		if w < h {
			cropH = w
		}
		cropW = cropH
		if cropW > w {
			cropW = w
			cropH = w
		}
	case "4:3":
		cropW = w
		cropH = int(math.Round(float64(cropW) / (4.0 / 3.0)))
		if cropH > h {
			cropH = h
			cropW = int(math.Round(float64(cropH) * (4.0 / 3.0)))
		}
	case "9:16":
		cropW = w
		cropH = int(math.Round(float64(cropW) / (9.0 / 16.0)))
		if cropH > h {
			cropH = h
			cropW = int(math.Round(float64(cropH) * (9.0 / 16.0)))
		}
	default:
		return nil
	}
	x := (w - cropW) / 2
	y := (h - cropH) / 2
	return &ImageCropRect{X: x, Y: y, W: cropW, H: cropH}
}

func TestEstimateGalleryExport_CropOutputDimensions(t *testing.T) {
	cases := []struct {
		fixture      string
		sourceW      int
		sourceH      int
		ratio        string
		wantW        int
		wantH        int
		maxBytes     int64
		allowSmaller bool
	}{
		{"ok-1920x1080.jpg", 1920, 1080, "1:1", 1080, 1080, XExportTargetBytes, false},
		{"ok-1920x1080.jpg", 1920, 1080, "4:3", 1440, 1080, XExportTargetBytes, false},
		{"ok-1920x1080.jpg", 1920, 1080, "9:16", 608, 1080, XExportTargetBytes, false},
		{"over-3840x2160.jpg", 3840, 2160, "1:1", 2160, 2160, XExportTargetBytes, true},
		{"over-3840x2160.jpg", 3840, 2160, "4:3", 2880, 2160, XExportTargetBytes, true},
		{"over-3840x2160.jpg", 3840, 2160, "9:16", 1215, 2160, XExportTargetBytes, true},
	}
	root := filepath.Join("..", "..", "frontend", "e2e", "fixtures", "gallery-export")
	for _, tc := range cases {
		src := filepath.Join(root, tc.fixture)
		if _, err := os.Stat(src); err != nil {
			t.Skipf("fixture missing: %v", err)
		}
		crop := cropRectForRatio(tc.sourceW, tc.sourceH, tc.ratio)
		if crop == nil {
			t.Fatalf("unknown ratio %s", tc.ratio)
		}
		res, err := EstimateGalleryExport(src, GalleryExportOptions{
			Crop:           crop,
			Format:         "jpeg",
			TargetMaxBytes: tc.maxBytes,
			AutoMode:       true,
		})
		if err != nil {
			t.Fatalf("%s %s: %v", tc.fixture, tc.ratio, err)
		}
		if tc.allowSmaller {
			if res.Width > tc.wantW || res.Height > tc.wantH {
				t.Fatalf("%s %s: got %dx%d want <= %dx%d", tc.fixture, tc.ratio, res.Width, res.Height, tc.wantW, tc.wantH)
			}
		} else if res.Width != tc.wantW || res.Height != tc.wantH {
			t.Fatalf("%s %s: got %dx%d want %dx%d", tc.fixture, tc.ratio, res.Width, res.Height, tc.wantW, tc.wantH)
		}
	}
}
