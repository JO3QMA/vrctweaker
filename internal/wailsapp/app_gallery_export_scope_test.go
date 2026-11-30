package wailsapp

import (
	"strings"
	"testing"
)

func TestScreenshotPathInGalleryScope_emptyPrefixFailsClosed(t *testing.T) {
	err := screenshotPathInGalleryScope("/Pictures/VRChat/a.png", "")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unresolved") {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestScreenshotPathInGalleryScope_requiresPrefix(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	err := screenshotPathInGalleryScope(`/Pictures/VRChat/2024/a.png`, prefix)
	if err != nil {
		t.Fatal(err)
	}
	err = screenshotPathInGalleryScope(`/Other/a.png`, prefix)
	if err == nil {
		t.Fatal("expected out of scope")
	}
}
