package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/localplayermoderations"
)

func TestBackupLocalPlayerModerations_uniqueNamesAndPrune(t *testing.T) {
	dir := t.TempDir()
	repo := NewLocalPlayerModerationsRepository(dir)
	path := filepath.Join(dir, testAccount+localplayermoderations.ShowHideFileSuffix)
	key := testAccount
	padded := key + strings.Repeat(" ", 64-len(key))
	body := []byte(padded + localplayermoderations.ValueHideAvatar + "\r\n")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := repo.Read(testAccount)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	for i := 0; i < localPlayerModerationsBackupKeep+3; i++ {
		if wErr := repo.Write(testAccount, f); wErr != nil {
			t.Fatalf("Write %d: %v", i, wErr)
		}
	}
	matches, err := filepath.Glob(path + localPlayerModerationsBackupSuffix + ".*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != localPlayerModerationsBackupKeep {
		t.Fatalf("want %d backups, got %d", localPlayerModerationsBackupKeep, len(matches))
	}
}
