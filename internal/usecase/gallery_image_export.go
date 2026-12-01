package usecase

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

const (
	// XExportTargetBytes is X (Twitter) still-image upload limit (5,000,000 bytes).
	XExportTargetBytes int64 = 5_000_000
	// GalleryExportSubdir is the folder beside a screenshot where exports are written.
	GalleryExportSubdir       = "vrctweaker-exports"
	galleryExportMaxSource    = 40 << 20
	galleryExportMaxLongEdge  = 7680 // VRChat camera / screenshot long edge
	galleryExportMaxShortEdge = 4320 // VRChat camera / screenshot short edge
	jpegQualityHigh           = 95
	jpegQualityLow            = 60
	minExportLongEdge         = 480
)

// ImageCropRect is a crop region in source-image pixel coordinates.
type ImageCropRect struct {
	X, Y, W, H int
}

// GalleryExportOptions controls resize/crop/compression for a gallery export.
type GalleryExportOptions struct {
	Crop           *ImageCropRect
	MaxLongEdge    int // 0 = no additional long-edge limit after crop
	Format         string
	JPEGQuality    int // 1–100; 0 means auto (binary search + resize) when TargetMaxBytes > 0
	TargetMaxBytes int64
	OutputDir      string // empty = default sibling export folder
	AutoMode       bool   // X preset: enforce target via quality + long-edge step-down
}

// GalleryExportResult describes an encoded export (path set only when written).
type GalleryExportResult struct {
	OutputPath          string
	Width               int
	Height              int
	ByteSize            int64
	UnadjustedByteSize  int64 // high-quality size at export long edge before auto step-down (0 if N/A)
	AutoReducedQuality  bool  // JPEG quality was lowered to meet target
	AutoReducedLongEdge bool  // long edge was stepped down to meet target
	JPEGQuality         int   // 0 when PNG
}

var (
	// galleryExportRename is os.Rename; tests may stub it.
	galleryExportRename = os.Rename
	// galleryPNGEncode is encodePNG; tests may stub it to count encode passes.
	galleryPNGEncode = encodePNG

	// ErrGalleryExportDimensionsTooLarge is returned when source pixels exceed the 8K cap.
	ErrGalleryExportDimensionsTooLarge = errors.New("gallery export image dimensions exceed 8K cap")
)

// pngAutoFirstPass carries the AutoMode nominal PNG encode for reuse in the size loop.
type pngAutoFirstPass struct {
	edge    int
	data    []byte
	w, h    int
	quality int
}

func validateGalleryExportDimensions(w, h int) error {
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid image dimensions")
	}
	long, short := w, h
	if short > long {
		long, short = short, long
	}
	if long > galleryExportMaxLongEdge || short > galleryExportMaxShortEdge {
		return ErrGalleryExportDimensionsTooLarge
	}
	return nil
}

// ImageFileDimensions reads width and height without full decode.
func ImageFileDimensions(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, fmt.Errorf("open image: %w", err)
	}
	defer func() { _ = f.Close() }()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, fmt.Errorf("decode image config: %w", err)
	}
	if err := validateGalleryExportDimensions(cfg.Width, cfg.Height); err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// ExportGalleryImage encodes sourcePath to a new file; the source file is never modified.
func ExportGalleryImage(sourcePath string, opts GalleryExportOptions) (GalleryExportResult, error) {
	opts = normalizeGalleryExportOptions(opts)
	res, data, err := encodeGalleryExport(sourcePath, opts)
	if err != nil {
		return GalleryExportResult{}, err
	}
	outDir, err := resolveExportOutputDir(sourcePath, opts.OutputDir)
	if err != nil {
		return GalleryExportResult{}, err
	}
	if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
		return GalleryExportResult{}, fmt.Errorf("create export dir: %w", mkErr)
	}
	ext := exportFileExt(opts.Format)
	base := exportBaseName(sourcePath) + "_export"
	outPath, err := uniqueExportPath(outDir, base, ext)
	if err != nil {
		return GalleryExportResult{}, err
	}
	if err := writeExportFileAtomic(outPath, data); err != nil {
		_ = os.Remove(outPath)
		return GalleryExportResult{}, err
	}
	res.OutputPath = outPath
	res.ByteSize = int64(len(data))
	return res, nil
}

// EstimateGalleryExport runs the same encode pipeline without writing a file.
func EstimateGalleryExport(sourcePath string, opts GalleryExportOptions) (GalleryExportResult, error) {
	res, data, err := encodeGalleryExport(sourcePath, opts)
	if err != nil {
		return GalleryExportResult{}, err
	}
	res.ByteSize = int64(len(data))
	return res, nil
}

func encodeGalleryExport(sourcePath string, opts GalleryExportOptions) (GalleryExportResult, []byte, error) {
	opts = normalizeGalleryExportOptions(opts)
	img, err := decodeGallerySourceImage(sourcePath)
	if err != nil {
		return GalleryExportResult{}, nil, err
	}
	if opts.Crop != nil {
		crop, cropErr := validateCropRect(img, *opts.Crop)
		if cropErr != nil {
			return GalleryExportResult{}, nil, cropErr
		}
		img = cropImage(img, crop)
	}
	var (
		unadjusted         int64
		nomW, nomH         int
		autoReduceQuality  bool
		autoReduceLongEdge bool
		pngFirst           *pngAutoFirstPass
	)
	if opts.AutoMode {
		longEdge := longEdgePixels(img)
		maxEdge := opts.MaxLongEdge
		if maxEdge <= 0 {
			maxEdge = longEdge
		}
		scaled := resizeMaxLongEdge(img, maxEdge)
		nomW, nomH = scaled.Bounds().Dx(), scaled.Bounds().Dy()
		if opts.Format == "png" {
			if nominal, q, nomErr := galleryPNGEncode(scaled); nomErr == nil {
				unadjusted = int64(len(nominal))
				target := opts.TargetMaxBytes
				if target <= 0 {
					target = XExportTargetBytes
				}
				if unadjusted <= target {
					return GalleryExportResult{
						Width:              nomW,
						Height:             nomH,
						UnadjustedByteSize: unadjusted,
						JPEGQuality:        q,
					}, nominal, nil
				}
				pngFirst = &pngAutoFirstPass{
					edge: maxEdge, data: append([]byte(nil), nominal...), w: nomW, h: nomH, quality: q,
				}
			}
		} else if nominal, _, nomErr := encodeJPEG(scaled, jpegQualityHigh); nomErr == nil {
			unadjusted = int64(len(nominal))
		}
	}
	data, quality, w, h, err := encodeGalleryImageFit(img, opts, pngFirst)
	if err != nil {
		return GalleryExportResult{}, nil, err
	}
	if opts.AutoMode && unadjusted > opts.TargetMaxBytes {
		autoReduceLongEdge = w < nomW || h < nomH
		autoReduceQuality = opts.Format == "jpeg" && quality < jpegQualityHigh
	}
	return GalleryExportResult{
		Width:               w,
		Height:              h,
		JPEGQuality:         quality,
		UnadjustedByteSize:  unadjusted,
		AutoReducedQuality:  autoReduceQuality,
		AutoReducedLongEdge: autoReduceLongEdge,
	}, data, nil
}

func normalizeGalleryExportOptions(opts GalleryExportOptions) GalleryExportOptions {
	opts.Format = strings.ToLower(strings.TrimSpace(opts.Format))
	if opts.Format == "" {
		opts.Format = "jpeg"
	}
	if opts.AutoMode {
		if opts.TargetMaxBytes <= 0 {
			opts.TargetMaxBytes = XExportTargetBytes
		}
		if opts.Format != "png" {
			opts.Format = "jpeg"
		}
	}
	return opts
}

func decodeGallerySourceImage(path string) (image.Image, error) {
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("source is not a regular file")
	}
	if info.Size() > galleryExportMaxSource {
		return nil, fmt.Errorf("source file too large")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open source: %w", err)
	}
	defer func() { _ = f.Close() }()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("decode image config: %w", err)
	}
	if dimErr := validateGalleryExportDimensions(cfg.Width, cfg.Height); dimErr != nil {
		return nil, dimErr
	}
	if _, seekErr := f.Seek(0, io.SeekStart); seekErr != nil {
		return nil, fmt.Errorf("rewind source: %w", seekErr)
	}
	limited := io.LimitReader(f, galleryExportMaxSource+1)
	img, format, err := image.Decode(limited)
	if err != nil {
		return nil, fmt.Errorf("decode source: %w", err)
	}
	switch format {
	case "png", "jpeg":
	default:
		return nil, fmt.Errorf("unsupported image format: %s", format)
	}
	return img, nil
}

func validateCropRect(img image.Image, crop ImageCropRect) (ImageCropRect, error) {
	b := img.Bounds()
	iw, ih := b.Dx(), b.Dy()
	if crop.W <= 0 || crop.H <= 0 {
		return ImageCropRect{}, fmt.Errorf("crop size must be positive")
	}
	if crop.X < 0 || crop.Y < 0 {
		return ImageCropRect{}, fmt.Errorf("crop origin out of bounds")
	}
	if crop.X+crop.W > iw || crop.Y+crop.H > ih {
		return ImageCropRect{}, fmt.Errorf("crop rect exceeds image bounds")
	}
	return crop, nil
}

func cropImage(img image.Image, crop ImageCropRect) image.Image {
	srcB := img.Bounds()
	rect := image.Rect(crop.X, crop.Y, crop.X+crop.W, crop.Y+crop.H)
	sub := image.NewRGBA(image.Rect(0, 0, crop.W, crop.H))
	draw.Draw(sub, sub.Bounds(), img, rect.Min.Add(srcB.Min), draw.Src)
	return sub
}

func encodeGalleryImageFit(img image.Image, opts GalleryExportOptions, pngFirst *pngAutoFirstPass) (data []byte, quality, w, h int, err error) {
	longEdge := longEdgePixels(img)
	maxEdge := opts.MaxLongEdge
	if maxEdge <= 0 {
		maxEdge = longEdge
	}
	if opts.AutoMode || opts.TargetMaxBytes > 0 {
		return encodeWithSizeAndQualityLoop(img, opts, maxEdge, pngFirst)
	}
	scaled := resizeMaxLongEdge(img, maxEdge)
	w, h = scaled.Bounds().Dx(), scaled.Bounds().Dy()
	data, quality, err = encodeStillImage(scaled, opts.Format, opts.JPEGQuality)
	return data, quality, w, h, err
}

func encodeWithSizeAndQualityLoop(img image.Image, opts GalleryExportOptions, startMaxEdge int, pngFirst *pngAutoFirstPass) ([]byte, int, int, int, error) {
	target := opts.TargetMaxBytes
	if target <= 0 && opts.AutoMode {
		target = XExportTargetBytes
	}
	edge := startMaxEdge
	loopMin := 1
	explicitLongEdgeBelowMin := false
	if opts.AutoMode {
		loopMin = minExportLongEdge
		if startMaxEdge <= 0 {
			if edge < minExportLongEdge {
				edge = minExportLongEdge
			}
		} else if startMaxEdge < minExportLongEdge {
			explicitLongEdgeBelowMin = true
		}
	}
	for edge >= loopMin || (explicitLongEdgeBelowMin && edge >= startMaxEdge) {
		var data []byte
		var q int
		var w, h int
		var err error
		if opts.Format == "png" && pngFirst != nil && edge == pngFirst.edge {
			data, q, w, h = pngFirst.data, pngFirst.quality, pngFirst.w, pngFirst.h
			pngFirst = nil
			if target <= 0 || int64(len(data)) <= target {
				return data, q, w, h, nil
			}
		} else {
			scaled := resizeMaxLongEdge(img, edge)
			w, h = scaled.Bounds().Dx(), scaled.Bounds().Dy()
			if opts.Format == "png" {
				data, q, err = galleryPNGEncode(scaled)
				if err != nil {
					return nil, 0, 0, 0, err
				}
				if target <= 0 || int64(len(data)) <= target {
					return data, q, w, h, nil
				}
			} else {
				fixedQ := opts.JPEGQuality
				if opts.AutoMode || fixedQ <= 0 {
					data, q, err = jpegBinarySearch(scaled, target, jpegQualityHigh, jpegQualityLow)
				} else {
					data, q, err = encodeJPEG(scaled, fixedQ)
				}
				if err != nil {
					return nil, 0, 0, 0, err
				}
				if target <= 0 || int64(len(data)) <= target {
					return data, q, w, h, nil
				}
			}
		}
		next := int(float64(edge) * 0.85)
		if next >= edge {
			next = edge - 1
		}
		edge = next
	}
	return nil, 0, 0, 0, fmt.Errorf("could not fit image within %d bytes", target)
}

func jpegBinarySearch(img image.Image, target int64, high, low int) ([]byte, int, error) {
	if target <= 0 {
		data, _, err := encodeJPEG(img, high)
		return data, high, err
	}
	bestData, bestQ := []byte(nil), low
	lo, hi := low, high
	for lo <= hi {
		mid := (lo + hi) / 2
		data, _, err := encodeJPEG(img, mid)
		if err != nil {
			return nil, 0, err
		}
		if int64(len(data)) <= target {
			bestData = data
			bestQ = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if bestData == nil {
		data, _, err := encodeJPEG(img, low)
		return data, low, err
	}
	return bestData, bestQ, nil
}

func encodeStillImage(img image.Image, format string, jpegQ int) ([]byte, int, error) {
	if format == "png" {
		return galleryPNGEncode(img)
	}
	if jpegQ <= 0 {
		jpegQ = jpegQualityHigh
	}
	return encodeJPEG(img, jpegQ)
}

func encodeJPEG(img image.Image, quality int) ([]byte, int, error) {
	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), quality, nil
}

func encodePNG(img image.Image) ([]byte, int, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), 0, nil
}

func resizeMaxLongEdge(img image.Image, maxEdge int) image.Image {
	if maxEdge <= 0 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return img
	}
	long := w
	if h > long {
		long = h
	}
	if long <= maxEdge {
		return img
	}
	var nw, nh int
	if w >= h {
		nw = maxEdge
		nh = int((int64(h) * int64(maxEdge)) / int64(w))
		if nh < 1 {
			nh = 1
		}
	} else {
		nh = maxEdge
		nw = int((int64(w) * int64(maxEdge)) / int64(h))
		if nw < 1 {
			nw = 1
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

func longEdgePixels(img image.Image) int {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w >= h {
		return w
	}
	return h
}

func resolveExportOutputDir(sourcePath, override string) (string, error) {
	if strings.TrimSpace(override) != "" {
		return "", fmt.Errorf("custom output dir is not supported")
	}
	parent := filepath.Dir(filepath.Clean(sourcePath))
	return filepath.Join(parent, GalleryExportSubdir), nil
}

// ErrGalleryExportPathNotInExportDir is returned when a path is not under GalleryExportSubdir.
var ErrGalleryExportPathNotInExportDir = errors.New("gallery export path is not under export directory")

// ValidateGalleryExportedOutputPath ensures path is under the default export folder beside a screenshot.
func ValidateGalleryExportedOutputPath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("path is empty")
	}
	path = filepath.Clean(path)
	parent := filepath.Dir(path)
	if filepath.Base(parent) != GalleryExportSubdir {
		return fmt.Errorf("%w", ErrGalleryExportPathNotInExportDir)
	}
	return nil
}

func exportFileExt(format string) string {
	if format == "png" {
		return ".png"
	}
	return ".jpg"
}

func exportBaseName(sourcePath string) string {
	base := filepath.Base(sourcePath)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

func uniqueExportPath(dir, base, ext string) (string, error) {
	tryReserve := func(candidate string) (string, error) {
		f, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			if os.IsExist(err) {
				return "", os.ErrExist
			}
			return "", fmt.Errorf("reserve export path: %w", err)
		}
		if closeErr := f.Close(); closeErr != nil {
			_ = os.Remove(candidate)
			return "", fmt.Errorf("reserve export path: %w", closeErr)
		}
		return candidate, nil
	}
	candidate := filepath.Join(dir, base+ext)
	if p, err := tryReserve(candidate); err == nil {
		return p, nil
	} else if !os.IsExist(err) {
		return "", err
	}
	for i := 1; i < 10_000; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if p, err := tryReserve(candidate); err == nil {
			return p, nil
		} else if !os.IsExist(err) {
			return "", err
		}
	}
	return "", fmt.Errorf("could not allocate unique export file name")
}

func writeExportFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".gallery-export-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp export: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	var existingMode os.FileMode
	if info, err := os.Stat(path); err == nil {
		existingMode = info.Mode()
	} else {
		existingMode = 0o644
	}

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp export: %w", err)
	}
	if err := tmp.Chmod(existingMode & os.ModePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp export: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp export: %w", err)
	}
	if err := galleryExportRename(tmpName, path); err != nil {
		return fmt.Errorf("replace export file: %w", err)
	}
	return nil
}
