package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVRChatConfigPathOrFallback_usesDataDir(t *testing.T) {
	t.Parallel()
	dir, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "config.json")
	got := VRChatConfigPathOrFallback()
	if got != want {
		t.Fatalf("VRChatConfigPathOrFallback() = %q, want %q", got, want)
	}
}

func TestVRChatLocalPlayerModerationsDir_underDataDir(t *testing.T) {
	t.Parallel()
	dir, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := VRChatLocalPlayerModerationsDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "LocalPlayerModerations")
	if got != want {
		t.Fatalf("VRChatLocalPlayerModerationsDir() = %q, want %q", got, want)
	}
}

func TestDefaultVRChatOutputLogDir_matchesConfigParent(t *testing.T) {
	t.Parallel()
	dir, err := VRChatDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if got := DefaultVRChatOutputLogDir(); got != dir {
		t.Fatalf("DefaultVRChatOutputLogDir() = %q, want %q", got, dir)
	}
}

func TestParseLibraryFolders_unescapesVDFBackslashes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	vdfPath := filepath.Join(dir, "libraryfolders.vdf")
	content := "\"libraryfolders\"\n{\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\SteamLibrary\"\n\t}\n}\n"
	if err := os.WriteFile(vdfPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got := parseLibraryFolders(vdfPath)
	if len(got) != 1 || got[0] != `D:\SteamLibrary` {
		t.Fatalf("parseLibraryFolders() = %#v, want D:\\SteamLibrary", got)
	}
}
