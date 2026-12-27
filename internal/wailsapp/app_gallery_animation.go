package wailsapp

import (
	"fmt"

	"vrchat-tweaker/internal/usecase"
)

func toGalleryAnimationOptions(dto GalleryAnimationOptionsDTO) usecase.GalleryAnimationOptions {
	return usecase.GalleryAnimationOptions{
		FrameIntervalMs: dto.FrameIntervalMs,
		Loop:            dto.Loop,
		MaxLongEdge:     dto.MaxLongEdge,
	}
}

func toGalleryAnimationResultDTO(r usecase.GalleryAnimationResult) GalleryAnimationResultDTO {
	return GalleryAnimationResultDTO{
		OutputPath:    r.OutputPath,
		Width:         r.Width,
		Height:        r.Height,
		ByteSize:      r.ByteSize,
		FrameCount:    r.FrameCount,
		ExceedsXLimit: r.ExceedsXLimit,
	}
}

func (a *App) resolveAnimationFramePaths(ids []string) ([]string, error) {
	if len(ids) < usecase.GalleryAnimationMinFrames {
		return nil, fmt.Errorf("animation requires at least %d frames", usecase.GalleryAnimationMinFrames)
	}
	if len(ids) > usecase.GalleryAnimationMaxFrames {
		return nil, fmt.Errorf("animation allows at most %d frames", usecase.GalleryAnimationMaxFrames)
	}
	paths := make([]string, 0, len(ids))
	for _, id := range ids {
		path, err := a.resolveScopedScreenshotPath(id)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path.String())
	}
	return paths, nil
}

// EstimateGalleryAnimation encodes the GIF in memory and returns size without writing a file.
func (a *App) EstimateGalleryAnimation(ids []string, opts GalleryAnimationOptionsDTO) (*GalleryAnimationResultDTO, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	paths, err := a.resolveAnimationFramePaths(ids)
	if err != nil {
		return nil, err
	}
	res, err := usecase.EstimateGalleryAnimation(paths, toGalleryAnimationOptions(opts))
	if err != nil {
		return nil, err
	}
	out := toGalleryAnimationResultDTO(res)
	return &out, nil
}

// CreateGalleryAnimation writes a GIF into the picture folder, registers it in Gallery, and returns the new row.
func (a *App) CreateGalleryAnimation(ids []string, opts GalleryAnimationOptionsDTO) (*GalleryAnimationResultDTO, error) {
	if err := a.requireReady(); err != nil {
		return nil, err
	}
	paths, err := a.resolveAnimationFramePaths(ids)
	if err != nil {
		return nil, err
	}
	root := a.resolveVRChatPictureWatchRoot()
	shot, res, err := a.media.CreateGalleryAnimation(a.ctx, paths, root, toGalleryAnimationOptions(opts))
	if err != nil {
		return nil, err
	}
	out := toGalleryAnimationResultDTO(res)
	out.Screenshot = toScreenshotDTO(shot)
	a.eventsEmit(galleryScreenshotsChangedEvent, struct{}{})
	return &out, nil
}

// ScreenshotPlaybackDataURL returns a data URL for the detail preview.
// GIF items return the original animation; stills return the JPEG thumbnail.
func (a *App) ScreenshotPlaybackDataURL(id string) (string, error) {
	if err := a.requireReady(); err != nil {
		return "", err
	}
	if _, err := a.resolveScopedScreenshotPath(id); err != nil {
		return "", err
	}
	return a.media.ScreenshotPlaybackDataURL(a.ctx, id)
}
