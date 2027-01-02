package usecase

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
	"vrchat-tweaker/internal/domain/media"
)

const (
	// XAnimationGIFTargetBytes is the X (Twitter) animated GIF upload guideline (15 MB).
	XAnimationGIFTargetBytes int64 = 15_000_000
	// GalleryAnimationMinFrames is the minimum number of source images.
	GalleryAnimationMinFrames = 2
	// GalleryAnimationMaxFrames is the maximum number of source images.
	GalleryAnimationMaxFrames = 30
	galleryAnimationMaxSource = 40 << 20
	// galleryAnimationPlaybackGIFDataURLMaxBytes caps GIF bytes inlined as a data URL.
	galleryAnimationPlaybackGIFDataURLMaxBytes = 64 << 20
	galleryAnimationPalette                    = 256
)

// GalleryAnimationOptions controls GIF encoding.
type GalleryAnimationOptions struct {
	FrameIntervalMs int
	Loop            bool
	MaxLongEdge     int
}

// GalleryAnimationResult describes an encoded animation GIF.
type GalleryAnimationResult struct {
	OutputPath    string
	Width         int
	Height        int
	ByteSize      int64
	FrameCount    int
	ExceedsXLimit bool
}

// NormalizeGalleryAnimationOptions fills defaults and validates allowed values.
func NormalizeGalleryAnimationOptions(opts GalleryAnimationOptions) (GalleryAnimationOptions, error) {
	if opts.FrameIntervalMs == 0 {
		opts.FrameIntervalMs = 200
	}
	if opts.MaxLongEdge == 0 {
		opts.MaxLongEdge = 720
	}
	switch opts.FrameIntervalMs {
	case 100, 200, 500, 1000:
	default:
		return GalleryAnimationOptions{}, fmt.Errorf("unsupported frame interval")
	}
	switch opts.MaxLongEdge {
	case 480, 720, 1080:
	default:
		return GalleryAnimationOptions{}, fmt.Errorf("unsupported output size")
	}
	return opts, nil
}

// GalleryAnimationDelayCs converts a millisecond interval to GIF delay (1/100 s).
func GalleryAnimationDelayCs(intervalMs int) int {
	if intervalMs < 10 {
		return 1
	}
	return intervalMs / 10
}

func validateGalleryAnimationPaths(paths []string) error {
	if len(paths) < GalleryAnimationMinFrames {
		return fmt.Errorf("animation requires at least %d frames", GalleryAnimationMinFrames)
	}
	if len(paths) > GalleryAnimationMaxFrames {
		return fmt.Errorf("animation allows at most %d frames", GalleryAnimationMaxFrames)
	}
	for _, p := range paths {
		if strings.ContainsAny(p, "\n\r") {
			return fmt.Errorf("invalid frame path")
		}
		if strings.TrimSpace(p) == "" {
			return fmt.Errorf("empty frame path")
		}
	}
	return nil
}

// EstimateGalleryAnimation encodes the GIF and returns size without writing a file.
func EstimateGalleryAnimation(ctx context.Context, paths []string, opts GalleryAnimationOptions) (GalleryAnimationResult, error) {
	var counter countingWriter
	res, err := encodeGalleryAnimationGIF(ctx, paths, opts, &counter)
	return res, err
}

// EncodeGalleryAnimationGIF builds an animated GIF from still frames.
// Mixed aspect ratios are letterboxed onto the first frame's aspect ratio, then
// scaled so the long edge matches opts.MaxLongEdge. Palette sampling and dithering
// each decode frames one at a time so fitted RGBA canvases are not all retained.
func EncodeGalleryAnimationGIF(ctx context.Context, paths []string, opts GalleryAnimationOptions) ([]byte, GalleryAnimationResult, error) {
	var buf bytes.Buffer
	res, err := encodeGalleryAnimationGIF(ctx, paths, opts, &buf)
	if err != nil {
		return nil, GalleryAnimationResult{}, err
	}
	return buf.Bytes(), res, nil
}

type countingWriter struct {
	n int64
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	return len(p), nil
}

type cancelWriter struct {
	ctx context.Context
	w   io.Writer
}

func (w cancelWriter) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.w.Write(p)
}

func encodeGalleryAnimationGIF(ctx context.Context, paths []string, opts GalleryAnimationOptions, w io.Writer) (GalleryAnimationResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return GalleryAnimationResult{}, err
	}
	opts, err := NormalizeGalleryAnimationOptions(opts)
	if err != nil {
		return GalleryAnimationResult{}, err
	}
	if vErr := validateGalleryAnimationPaths(paths); vErr != nil {
		return GalleryAnimationResult{}, vErr
	}

	const sampleLimit = 12_000
	perFrameSamples := sampleLimit / len(paths)
	if perFrameSamples < 1 {
		perFrameSamples = 1
	}

	var canvasW, canvasH int
	samples := make([]color.RGBA, 0, sampleLimit)
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return GalleryAnimationResult{}, err
		}
		src, decErr := decodeAnimationSourceFrame(path)
		if decErr != nil {
			return GalleryAnimationResult{}, decErr
		}
		if i == 0 {
			canvasW, canvasH = animationCanvasSize(src.Bounds().Dx(), src.Bounds().Dy(), opts.MaxLongEdge)
			if canvasW < 1 || canvasH < 1 {
				return GalleryAnimationResult{}, fmt.Errorf("invalid canvas size")
			}
		}
		fitted := fitAnimationFrame(src, canvasW, canvasH)
		samples = appendAnimationFrameSamples(samples, fitted, perFrameSamples, sampleLimit)
	}

	if err := ctx.Err(); err != nil {
		return GalleryAnimationResult{}, err
	}
	palette := buildAnimationPaletteFromSamples(samples, galleryAnimationPalette)
	delay := GalleryAnimationDelayCs(opts.FrameIntervalMs)
	loopCount := -1
	if opts.Loop {
		loopCount = 0
	}

	out := &gif.GIF{
		Image:     make([]*image.Paletted, 0, len(paths)),
		Delay:     make([]int, 0, len(paths)),
		LoopCount: loopCount,
		Config: image.Config{
			ColorModel: palette,
			Width:      canvasW,
			Height:     canvasH,
		},
	}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return GalleryAnimationResult{}, err
		}
		src, decErr := decodeAnimationSourceFrame(path)
		if decErr != nil {
			return GalleryAnimationResult{}, decErr
		}
		fitted := fitAnimationFrame(src, canvasW, canvasH)
		paletted := image.NewPaletted(fitted.Bounds(), palette)
		xdraw.FloydSteinberg.Draw(paletted, paletted.Bounds(), fitted, image.Point{})
		out.Image = append(out.Image, paletted)
		out.Delay = append(out.Delay, delay)
	}

	counter := &countingWriter{}
	cw := cancelWriter{ctx: ctx, w: io.MultiWriter(w, counter)}
	if err := gif.EncodeAll(cw, out); err != nil {
		return GalleryAnimationResult{}, fmt.Errorf("encode gif: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return GalleryAnimationResult{}, err
	}
	res := GalleryAnimationResult{
		Width:         canvasW,
		Height:        canvasH,
		ByteSize:      counter.n,
		FrameCount:    len(paths),
		ExceedsXLimit: counter.n > XAnimationGIFTargetBytes,
	}
	return res, nil
}

func animationCanvasSize(srcW, srcH, maxLongEdge int) (int, int) {
	if srcW <= 0 || srcH <= 0 {
		return 0, 0
	}
	long := srcW
	if srcH > long {
		long = srcH
	}
	if long == maxLongEdge {
		return srcW, srcH
	}
	if srcW >= srcH {
		nw := maxLongEdge
		nh := int((int64(srcH) * int64(maxLongEdge)) / int64(srcW))
		if nh < 1 {
			nh = 1
		}
		return nw, nh
	}
	nh := maxLongEdge
	nw := int((int64(srcW) * int64(maxLongEdge)) / int64(srcH))
	if nw < 1 {
		nw = 1
	}
	return nw, nh
}

func fitAnimationFrame(src image.Image, canvasW, canvasH int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.Black}, image.Point{}, draw.Src)

	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	scaleW := float64(canvasW) / float64(sw)
	scaleH := float64(canvasH) / float64(sh)
	scale := scaleW
	if scaleH < scale {
		scale = scaleH
	}
	nw := int(float64(sw) * scale)
	nh := int(float64(sh) * scale)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	if nw > canvasW {
		nw = canvasW
	}
	if nh > canvasH {
		nh = canvasH
	}
	ox := (canvasW - nw) / 2
	oy := (canvasH - nh) / 2
	xdraw.CatmullRom.Scale(dst, image.Rect(ox, oy, ox+nw, oy+nh), src, sb, xdraw.Src, nil)
	return dst
}

func decodeAnimationSourceFrame(path string) (image.Image, error) {
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat frame: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("frame is not a regular file")
	}
	if info.Size() > galleryAnimationMaxSource {
		return nil, fmt.Errorf("frame file too large")
	}
	if !media.IsGalleryImagePath(path) {
		return nil, fmt.Errorf("unsupported frame type")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open frame: %w", err)
	}
	defer func() { _ = f.Close() }()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("decode frame config: %w", err)
	}
	if dimErr := validateGalleryExportDimensions(cfg.Width, cfg.Height); dimErr != nil {
		return nil, dimErr
	}
	if _, seekErr := f.Seek(0, io.SeekStart); seekErr != nil {
		return nil, fmt.Errorf("rewind frame: %w", seekErr)
	}
	img, format, err := image.Decode(io.LimitReader(f, galleryAnimationMaxSource+1))
	if err != nil {
		return nil, fmt.Errorf("decode frame: %w", err)
	}
	switch format {
	case "png", "jpeg", "gif":
	default:
		return nil, fmt.Errorf("unsupported frame format: %s", format)
	}
	return img, nil
}

type colorBox struct {
	colors []color.RGBA
}

func buildAnimationPaletteFromSamples(samples []color.RGBA, maxColors int) color.Palette {
	if maxColors < 2 {
		maxColors = 2
	}
	if maxColors > 256 {
		maxColors = 256
	}
	if len(samples) == 0 {
		return color.Palette{color.Black, color.White}
	}
	boxes := []colorBox{{colors: samples}}
	for len(boxes) < maxColors {
		idx := widestColorBox(boxes)
		if idx < 0 {
			break
		}
		a, b, ok := splitColorBox(boxes[idx])
		if !ok {
			break
		}
		boxes[idx] = a
		boxes = append(boxes, b)
	}
	pal := make(color.Palette, 0, len(boxes))
	seen := make(map[color.RGBA]struct{}, len(boxes))
	for _, box := range boxes {
		c := averageColor(box.colors)
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		pal = append(pal, c)
	}
	if len(pal) == 0 {
		return color.Palette{color.Black, color.White}
	}
	return pal
}

func sampleAnimationColors(frames []*image.RGBA, limit int) []color.RGBA {
	out := make([]color.RGBA, 0, limit)
	if len(frames) == 0 || limit <= 0 {
		return out
	}
	per := limit / len(frames)
	if per < 1 {
		per = 1
	}
	for _, fr := range frames {
		out = appendAnimationFrameSamples(out, fr, per, limit)
		if len(out) >= limit {
			return out
		}
	}
	return out
}

func appendAnimationFrameSamples(out []color.RGBA, fr *image.RGBA, per, limit int) []color.RGBA {
	if fr == nil || per < 1 || limit <= 0 || len(out) >= limit {
		return out
	}
	b := fr.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return out
	}
	step := 1
	total := w * h
	if total > per {
		step = total / per
		if step < 1 {
			step = 1
		}
	}
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if i%step == 0 {
				out = append(out, fr.RGBAAt(x, y))
				if len(out) >= limit {
					return out
				}
			}
			i++
		}
	}
	return out
}

func widestColorBox(boxes []colorBox) int {
	best := -1
	bestRange := 0
	for i, box := range boxes {
		if len(box.colors) < 2 {
			continue
		}
		r := colorBoxRange(box.colors)
		if r > bestRange {
			bestRange = r
			best = i
		}
	}
	return best
}

func colorBoxRange(colors []color.RGBA) int {
	minR, minG, minB := 255, 255, 255
	maxR, maxG, maxB := 0, 0, 0
	for _, c := range colors {
		if int(c.R) < minR {
			minR = int(c.R)
		}
		if int(c.G) < minG {
			minG = int(c.G)
		}
		if int(c.B) < minB {
			minB = int(c.B)
		}
		if int(c.R) > maxR {
			maxR = int(c.R)
		}
		if int(c.G) > maxG {
			maxG = int(c.G)
		}
		if int(c.B) > maxB {
			maxB = int(c.B)
		}
	}
	dr, dg, db := maxR-minR, maxG-minG, maxB-minB
	if dg > dr && dg >= db {
		return dg
	}
	if db > dr && db > dg {
		return db
	}
	return dr
}

func splitColorBox(box colorBox) (colorBox, colorBox, bool) {
	if len(box.colors) < 2 {
		return colorBox{}, colorBox{}, false
	}
	minR, minG, minB := 255, 255, 255
	maxR, maxG, maxB := 0, 0, 0
	for _, c := range box.colors {
		if int(c.R) < minR {
			minR = int(c.R)
		}
		if int(c.G) < minG {
			minG = int(c.G)
		}
		if int(c.B) < minB {
			minB = int(c.B)
		}
		if int(c.R) > maxR {
			maxR = int(c.R)
		}
		if int(c.G) > maxG {
			maxG = int(c.G)
		}
		if int(c.B) > maxB {
			maxB = int(c.B)
		}
	}
	dr, dg, db := maxR-minR, maxG-minG, maxB-minB
	channel := 0
	if dg >= dr && dg >= db {
		channel = 1
	} else if db >= dr && db >= dg {
		channel = 2
	}
	colors := append([]color.RGBA(nil), box.colors...)
	sortColorsByChannel(colors, channel)
	mid := len(colors) / 2
	if mid == 0 || mid == len(colors) {
		return colorBox{}, colorBox{}, false
	}
	return colorBox{colors: colors[:mid]}, colorBox{colors: colors[mid:]}, true
}

func sortColorsByChannel(colors []color.RGBA, channel int) {
	sort.Slice(colors, func(i, j int) bool {
		return channelValue(colors[i], channel) < channelValue(colors[j], channel)
	})
}

func channelValue(c color.RGBA, channel int) uint8 {
	switch channel {
	case 1:
		return c.G
	case 2:
		return c.B
	default:
		return c.R
	}
}

func averageColor(colors []color.RGBA) color.RGBA {
	if len(colors) == 0 {
		return color.RGBA{A: 255}
	}
	var r, g, b int
	for _, c := range colors {
		r += int(c.R)
		g += int(c.G)
		b += int(c.B)
	}
	n := len(colors)
	return color.RGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: 255}
}

func pathInsideGalleryRoot(path, root string) error {
	if strings.ContainsAny(path, "\n\r") || strings.ContainsAny(root, "\n\r") {
		return fmt.Errorf("invalid path")
	}
	root = filepath.Clean(strings.TrimSpace(root))
	path = filepath.Clean(strings.TrimSpace(path))
	if root == "" || root == "." {
		return fmt.Errorf("gallery root is unresolved")
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("gallery root not found")
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("frame file not found")
	}
	prefix := media.PictureFolderPathPrefix(resolvedRoot)
	return media.ScreenshotPathInGalleryScope(resolvedPath, prefix)
}

// CreateGalleryAnimation encodes frames, writes a GIF under the picture folder, and ingests it.
func (uc *MediaUseCase) CreateGalleryAnimation(ctx context.Context, paths []string, pictureRoot string, opts GalleryAnimationOptions) (*media.Screenshot, GalleryAnimationResult, error) {
	if err := validateGalleryAnimationPaths(paths); err != nil {
		return nil, GalleryAnimationResult{}, err
	}
	for _, p := range paths {
		if err := pathInsideGalleryRoot(p, pictureRoot); err != nil {
			return nil, GalleryAnimationResult{}, err
		}
	}
	data, res, err := EncodeGalleryAnimationGIF(ctx, paths, opts)
	if err != nil {
		return nil, GalleryAnimationResult{}, err
	}
	outDir := filepath.Join(filepath.Clean(pictureRoot), GalleryExportSubdir)
	if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
		return nil, GalleryAnimationResult{}, fmt.Errorf("create animation dir: %w", mkErr)
	}
	base := "animation_" + time.Now().Format("20060102_150405")
	outPath, err := uniqueExportPath(outDir, base, ".gif")
	if err != nil {
		return nil, GalleryAnimationResult{}, err
	}
	if err := writeExportFileAtomic(outPath, data); err != nil {
		_ = os.Remove(outPath)
		return nil, GalleryAnimationResult{}, err
	}
	shot, _, ingestErr := uc.IngestScreenshotFile(ctx, outPath)
	if ingestErr != nil {
		_ = os.Remove(outPath)
		return nil, GalleryAnimationResult{}, ingestErr
	}
	if shot == nil {
		_ = os.Remove(outPath)
		return nil, GalleryAnimationResult{}, fmt.Errorf("failed to register animation in gallery")
	}
	res.OutputPath = outPath
	res.ByteSize = int64(len(data))
	return shot, res, nil
}

// ScreenshotPlaybackDataURL returns a data URL for detail playback.
// GIF files are returned as image/gif so the WebView can animate them; stills use the JPEG thumbnail.
func (uc *MediaUseCase) ScreenshotPlaybackDataURL(ctx context.Context, id string) (string, error) {
	if strings.TrimSpace(id) == "" {
		return "", fmt.Errorf("screenshot id is empty")
	}
	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	if s == nil {
		return "", errScreenshotNotFound
	}
	path := filepath.Clean(s.FilePath)
	if !media.IsGalleryGIFPath(path) {
		return uc.ScreenshotThumbnailDataURL(ctx, id)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("stat screenshot file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("screenshot path is not a regular file")
	}
	if info.Size() > galleryAnimationPlaybackGIFDataURLMaxBytes {
		return uc.ScreenshotThumbnailDataURL(ctx, id)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read gif: %w", err)
	}
	return "data:image/gif;base64," + base64.StdEncoding.EncodeToString(data), nil
}
