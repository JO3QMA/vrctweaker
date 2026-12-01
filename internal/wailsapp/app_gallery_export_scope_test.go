package wailsapp

import (
	"path/filepath"
	"strings"
	"testing"

	"vrchat-tweaker/internal/usecase"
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

func TestValidateExportedRevealPath_acceptsScopedExportPath(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := filepath.Join(`/Pictures/VRChat/2024`, usecase.GalleryExportSubdir, `shot_export.jpg`)
	if err := validateExportedRevealPath(path, prefix); err != nil {
		t.Fatal(err)
	}
}

func TestValidateExportedRevealPath_rejectsOutsideGalleryScope(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := filepath.Join(`/Other`, usecase.GalleryExportSubdir, `shot_export.jpg`)
	if err := validateExportedRevealPath(path, prefix); err == nil {
		t.Fatal("expected out of gallery scope")
	}
}

func TestValidateExportedRevealPath_rejectsOutsideExportSubdir(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := `/Pictures/VRChat/2024/shot_export.jpg`
	if err := validateExportedRevealPath(path, prefix); err == nil {
		t.Fatal("expected path outside export subdir")
	}
}

func TestValidateExportedRevealPath_rejectsDotDotOutsideGalleryAfterClean(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	raw := filepath.Join(`/Pictures/VRChat/x/..`, `..`, `..`, `tmp`, usecase.GalleryExportSubdir, `a.jpg`)
	if err := validateExportedRevealPath(raw, prefix); err == nil {
		t.Fatal("expected rejection when clean path escapes gallery scope")
	}
}
