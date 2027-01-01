package media

import "testing"

func TestIsGalleryImageExt(t *testing.T) {
	if !IsGalleryImageExt(".gif") || !IsGalleryImageExt(".PNG") || !IsGalleryImagePath("/a.jpeg") {
		t.Fatal("expected png/jpeg/gif to be gallery images")
	}
	if IsGalleryImageExt(".txt") || IsGalleryImagePath("/a.webp") {
		t.Fatal("unsupported extensions should be rejected")
	}
	if !IsGalleryGIFPath("/anim.GIF") || IsGalleryGIFPath("/shot.png") {
		t.Fatal("GIF path detection")
	}
}

func TestIsGalleryMetadataExt(t *testing.T) {
	if !IsGalleryMetadataExt(".jpg") || !IsGalleryMetadataExt(".JPEG") || !IsGalleryMetadataExt(".png") {
		t.Fatal("jpeg and png should support gallery metadata")
	}
	if IsGalleryMetadataExt(".gif") || IsGalleryMetadataExt(".webp") {
		t.Fatal("gif and other formats should not support gallery metadata")
	}
}
