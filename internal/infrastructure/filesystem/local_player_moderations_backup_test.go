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
	path := filepath.Join(dir, testAccount+localplayermoderations.ShowHideFileSuffix)
	key := testAccount
	padded := key + strings.Repeat(" ", 64-len(key))
	body := []byte(padded + localplayermoderations.ValueHideAvatar + "\r\n")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < localPlayerModerationsBackupKeep+3; i++ {
		if err := backupLocalPlayerModerations(path); err != nil {
			t.Fatalf("backup %d: %v", i, err)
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
