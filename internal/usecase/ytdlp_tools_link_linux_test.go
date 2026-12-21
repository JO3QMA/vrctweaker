//go:build linux

package usecase

import (
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/platform/paths"
)

func TestOfficialYTDLPCachePath_linuxUsesAppData(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	got, err := OfficialYTDLPCachePath()
	if err != nil {
		t.Fatal(err)
	}
	appData, err := paths.AppDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(appData, "ytdlp", "yt-dlp.exe")
	if got != want {
		t.Fatalf("OfficialYTDLPCachePath() = %q, want %q", got, want)
	}
}

func TestVRChatYTDLPToolsPath_linuxUsesDataDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	got, err := VRChatYTDLPToolsPath()
	if err != nil {
		t.Fatal(err)
	}
	dataDir, err := paths.VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dataDir, "Tools", "yt-dlp.exe")
	if got != want {
		t.Fatalf("VRChatYTDLPToolsPath() = %q, want %q", got, want)
	}
}
