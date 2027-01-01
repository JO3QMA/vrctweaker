package paths

import (
	"path/filepath"
	"testing"
)

func TestLocalAppDataLowFallback_siblingOfLocalAppData(t *testing.T) {
	local := filepath.Join(t.TempDir(), "AppData", "Local")
	got, err := localAppDataLowFallback(local, "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(local), "LocalLow")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLocalAppDataLowFallback_relativeLocalAppDataUsesProfile(t *testing.T) {
	home := t.TempDir()
	got, err := localAppDataLowFallback("Local", home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "AppData", "LocalLow")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLocalAppDataLowFallback_trailingSeparatorUsesSibling(t *testing.T) {
	local := filepath.Join(t.TempDir(), "AppData", "Local") + string(filepath.Separator)
	got, err := localAppDataLowFallback(local, "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(filepath.Clean(local)), "LocalLow")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLocalAppDataLowFallback_relativeParentUsesProfile(t *testing.T) {
	home := t.TempDir()
	got, err := localAppDataLowFallback(filepath.Join("AppData", "Local"), home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "AppData", "LocalLow")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLocalAppDataLowFallback_rejectsUnusableInputs(t *testing.T) {
	if _, err := localAppDataLowFallback("", ""); err == nil {
		t.Fatal("empty env should fail")
	}
	if _, err := localAppDataLowFallback("Local", ""); err == nil {
		t.Fatal("relative LOCALAPPDATA without profile should fail")
	}
	if _, err := localAppDataLowFallback("Local", "."); err == nil {
		t.Fatal("dot profile should fail")
	}
}
