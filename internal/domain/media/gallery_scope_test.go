package media

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPictureFolderPathPrefix(t *testing.T) {
	root := filepath.Join("C:", "Pictures", "VRChat")
	got := PictureFolderPathPrefix(root)
	want := root + string(filepath.Separator)
	if got != want {
		t.Fatalf("PictureFolderPathPrefix() = %q, want %q", got, want)
	}

	if PictureFolderPathPrefix("") != "" {
		t.Fatal("empty root should yield empty prefix")
	}
}

func TestPictureFolderPathPrefix_doesNotMatchSiblingFolderNames(t *testing.T) {
	root := filepath.Join("C:", "Pictures", "VRChat")
	prefix := filepath.ToSlash(PictureFolderPathPrefix(root))
	sibling := filepath.ToSlash(filepath.Join("C:", "Pictures", "VRChat_old", "shot.png"))
	if strings.HasPrefix(sibling, prefix) {
		t.Fatalf("prefix %q should not match sibling path %q", prefix, sibling)
	}
	inScope := filepath.ToSlash(filepath.Join(root, "shot.png"))
	if !strings.HasPrefix(inScope, prefix) {
		t.Fatalf("prefix %q should match in-scope path %q", prefix, inScope)
	}
}

func TestScreenshotPathInGalleryScope_emptyPrefixFailsClosed(t *testing.T) {
	err := ScreenshotPathInGalleryScope("/Pictures/VRChat/a.png", "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestPathHasGalleryScopePrefix_emptyPrefixFailsClosed(t *testing.T) {
	if PathHasGalleryScopePrefix("/Pictures/VRChat/a.png", "", false) {
		t.Fatal("empty prefix must not match")
	}
}

func TestPathHasGalleryScopePrefix_rejectsCleanedTraversal(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	if PathHasGalleryScopePrefix(`/Pictures/VRChat/../../etc/passwd`, prefix, false) {
		t.Fatal("cleaned traversal path must be rejected")
	}
}

func TestScreenshotPathInGalleryScope_unresolvedSentinel(t *testing.T) {
	err := ScreenshotPathInGalleryScope("/Pictures/VRChat/a.png", "")
	if err == nil {
		t.Fatal("expected error")
	}
	if err != ErrGalleryScopeUnresolved {
		t.Fatalf("got %v, want ErrGalleryScopeUnresolved", err)
	}
}

func TestPathHasGalleryScopePrefix_caseSensitivity(t *testing.T) {
	prefix := `C:/Users/Alice/Pictures/VRChat/`
	mixedCase := `c:/users/alice/pictures/vrchat/2026/shot.png`
	sibling := `c:/users/alice/pictures/vrchat_old/shot.png`

	if !PathHasGalleryScopePrefix(mixedCase, prefix, true) {
		t.Fatalf("expected case-insensitive match for %q under %q", mixedCase, prefix)
	}
	if PathHasGalleryScopePrefix(sibling, prefix, true) {
		t.Fatalf("expected sibling folder %q to be rejected under %q", sibling, prefix)
	}
	if PathHasGalleryScopePrefix(mixedCase, prefix, false) {
		t.Fatalf("expected case-sensitive mismatch for %q under %q", mixedCase, prefix)
	}
}
