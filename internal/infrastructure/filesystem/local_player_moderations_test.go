package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/localplayermoderations"
)

const testAccount = "usr_11111111-2222-3333-4444-555555555555"

func TestLocalPlayerModerationsRepository_roundTrip(t *testing.T) {
	dir := t.TempDir()
	repo := NewLocalPlayerModerationsRepository(dir)
	key := testAccount
	const keyWidth = 64
	padded := key + strings.Repeat(" ", keyWidth-len(key))
	orig := padded + localplayermoderations.ValueHideAvatar + "\r\n"
	path := filepath.Join(dir, testAccount+localplayermoderations.ShowHideFileSuffix)
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	f, err := repo.Read(testAccount)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	f.Lines[0].Entry.Value = localplayermoderations.ValueShowAvatar
	if wErr := repo.Write(testAccount, f); wErr != nil {
		t.Fatalf("Write: %v", wErr)
	}
	matches, gErr := filepath.Glob(
		path + localPlayerModerationsBackupSuffix + ".*",
	)
	if gErr != nil || len(matches) == 0 {
		t.Fatalf("backup missing: glob=%v err=%v", matches, gErr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), localplayermoderations.ValueShowAvatar) {
		t.Fatalf("data %q", data)
	}
}
