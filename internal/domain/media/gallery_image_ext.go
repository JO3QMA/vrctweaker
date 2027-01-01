package media

import (
	"path/filepath"
	"strings"
)

// IsGalleryImageExt reports whether ext (with leading dot) is a Gallery image type.
func IsGalleryImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	default:
		return false
	}
}

// IsGalleryImagePath reports whether path has a Gallery image extension.
func IsGalleryImagePath(path string) bool {
	return IsGalleryImageExt(filepath.Ext(path))
}

// IsGalleryGIFPath reports whether path is a .gif file.
func IsGalleryGIFPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".gif")
}

// IsGalleryMetadataExt reports whether ext (with leading dot) can store Gallery XMP/EXIF metadata.
func IsGalleryMetadataExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}
