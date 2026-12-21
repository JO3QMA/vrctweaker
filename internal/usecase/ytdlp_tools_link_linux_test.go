//go:build linux

package usecase

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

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

func TestWaitUntilUnlocked_linuxSkipsTextBusyOpen(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "busy-bin")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nwhile true; do sleep 0.1; done\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	if err := waitUntilUnlocked(bin, 200*time.Millisecond); err != nil {
		t.Fatalf("Linux replace must not fail while the binary is executing: %v", err)
	}
}
