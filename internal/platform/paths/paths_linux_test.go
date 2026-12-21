//go:build linux

package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVRChatDataDir_linuxFallsBackWithoutProton(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "VRChat", "VRChat")
	if got != want {
		t.Fatalf("VRChatDataDir() = %q, want %q", got, want)
	}
}

func TestVRChatDataDir_linuxPrefersProtonPrefixWithConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	dataDir := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != dataDir {
		t.Fatalf("VRChatDataDir() = %q, want Proton path %q", got, dataDir)
	}
}

func TestVRChatDataDir_linuxPrefersPrefixWithLogsOverEmptyPrefix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	empty := protonDataDir(home, ".steam", "steam")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	withLogs := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(withLogs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(withLogs, "output_log_12-00-00.txt"), []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != withLogs {
		t.Fatalf("VRChatDataDir() = %q, want prefix with logs %q", got, withLogs)
	}
}

func TestVRChatDataDir_linuxReadsLibraryFoldersVDF(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	steamRoot := filepath.Join(home, ".local", "share", "Steam")
	extraLib := filepath.Join(home, "games", "SteamLibrary")
	vdfDir := filepath.Join(steamRoot, "steamapps")
	if err := os.MkdirAll(vdfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	vdf := `"libraryfolders"
{
	"0"
	{
		"path"		"` + steamRoot + `"
	}
	"1"
	{
		"path"		"` + extraLib + `"
	}
}
`
	if err := os.WriteFile(filepath.Join(vdfDir, "libraryfolders.vdf"), []byte(vdf), 0o644); err != nil {
		t.Fatal(err)
	}

	dataDir := filepath.Join(extraLib, "steamapps", "compatdata", "438100", "pfx", "drive_c", "users", "steamuser", "AppData", "LocalLow", "VRChat", "VRChat")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != dataDir {
		t.Fatalf("VRChatDataDir() = %q, want extra library path %q", got, dataDir)
	}
}

func TestVRChatDataDir_linuxDetectsFlatpakSteam(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	dataDir := protonDataDir(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != dataDir {
		t.Fatalf("VRChatDataDir() = %q, want Flatpak Proton path %q", got, dataDir)
	}
}

func TestVRChatDataDir_localAppDataWinsOverProton(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	localAppData := filepath.Join(home, "AppData", "Local")
	t.Setenv("LOCALAPPDATA", localAppData)

	dataDir := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(localAppData), "LocalLow", "VRChat", "VRChat")
	if got != want {
		t.Fatalf("VRChatDataDir() = %q, want LOCALAPPDATA rule %q", got, want)
	}
}

func TestDefaultVRChatPictureFolder_linuxUsesProtonPictures(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	dataDir := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := DefaultVRChatPictureFolder()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "Steam", "steamapps", "compatdata", "438100", "pfx", "drive_c", "users", "steamuser", "Pictures", "VRChat")
	if got != want {
		t.Fatalf("DefaultVRChatPictureFolder() = %q, want %q", got, want)
	}
}

func TestDefaultVRChatPictureFolder_linuxFallsBackToHomePictures(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")

	got, err := DefaultVRChatPictureFolder()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "Pictures", "VRChat")
	if got != want {
		t.Fatalf("DefaultVRChatPictureFolder() = %q, want %q", got, want)
	}
}

func TestVRChatRoamingAppDataDir_linuxIgnoresHostAPPDATA(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("APPDATA", filepath.Join(home, "host-appdata"))

	dataDir := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatRoamingAppDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "Steam", "steamapps", "compatdata", "438100", "pfx", "drive_c", "users", "steamuser", "AppData", "Roaming")
	if got != want {
		t.Fatalf("VRChatRoamingAppDataDir() = %q, want Proton roaming %q", got, want)
	}
}

func TestVRChatRoamingAppDataDir_linuxMissingProtonIsSentinel(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("APPDATA", "")

	_, err := VRChatRoamingAppDataDir()
	if err != ErrProtonVRChatNotFound {
		t.Fatalf("VRChatRoamingAppDataDir() error = %v, want %v", err, ErrProtonVRChatNotFound)
	}
}

func TestVRChatRoamingAppDataDir_linuxUsesProtonRoaming(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("APPDATA", "")

	dataDir := protonDataDir(home, ".local", "share", "Steam")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := VRChatRoamingAppDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "Steam", "steamapps", "compatdata", "438100", "pfx", "drive_c", "users", "steamuser", "AppData", "Roaming")
	if got != want {
		t.Fatalf("VRChatRoamingAppDataDir() = %q, want %q", got, want)
	}
}

func protonDataDir(home string, steamParts ...string) string {
	parts := append([]string{home}, steamParts...)
	parts = append(parts, "steamapps", "compatdata", "438100", "pfx", "drive_c", "users", "steamuser", "AppData", "LocalLow", "VRChat", "VRChat")
	return filepath.Join(parts...)
}
