package usecase

import "vrchat-tweaker/internal/domain/media"

// IsGalleryImageExt reports whether ext (with leading dot) is a Gallery image type.
func IsGalleryImageExt(ext string) bool {
	return media.IsGalleryImageExt(ext)
}

// IsGalleryImagePath reports whether path has a Gallery image extension.
func IsGalleryImagePath(path string) bool {
	return media.IsGalleryImagePath(path)
}

// IsGalleryGIFPath reports whether path is a .gif file.
func IsGalleryGIFPath(path string) bool {
	return media.IsGalleryGIFPath(path)
}
