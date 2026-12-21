package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrite_createsNewFileWithDefaultMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.txt")
	if err := Write(path, []byte("hello"), Options{}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != DefaultFileMode {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), DefaultFileMode)
	}
}

func TestWrite_preservesExistingMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.json")
	if err := os.WriteFile(path, []byte("v1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte("v2"), Options{}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "v2" {
		t.Fatalf("got %q, want v2", got)
	}
}

func TestWrite_rejectsInvalidPathsAndDirectories(t *testing.T) {
	if err := Write("", []byte("x"), Options{}); err == nil {
		t.Fatal("expected error for empty path")
	}
	if err := Write(filepath.Join(t.TempDir(), "bad\nname"), []byte("x"), Options{}); err == nil {
		t.Fatal("expected error for newline in path")
	}
	if err := Write(filepath.Join(t.TempDir(), "bad\rname"), []byte("x"), Options{}); err == nil {
		t.Fatal("expected error for CR in path")
	}
	dir := t.TempDir()
	if err := Write(dir, []byte("x"), Options{}); err == nil {
		t.Fatal("expected error when target is directory")
	}
}

func TestWrite_requireExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.bin")
	err := Write(path, []byte("x"), Options{RequireExisting: true})
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want os.ErrNotExist", err)
	}
}

func TestWrite_cleansTempOnRenameError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "target.txt")
	wantErr := errors.New("simulated rename failure")
	err := Write(path, []byte("data"), Options{
		TempPattern: ".test-clean-*.tmp",
		Rename: func(_, _ string) error {
			return wantErr
		},
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, ent := range entries {
		if strings.HasPrefix(ent.Name(), ".test-clean-") {
			t.Fatalf("temp file leaked: %s", ent.Name())
		}
	}
}

func TestWriteWithBackup_rotatesAndPreservesContentAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("v0"), 0o600); err != nil {
		t.Fatal(err)
	}
	const keep = 3
	for i := 0; i < keep+2; i++ {
		if err := WriteWithBackup(
			path,
			[]byte("next"),
			Options{},
			BackupOptions{Keep: keep},
		); err != nil {
			t.Fatalf("WriteWithBackup %d: %v", i, err)
		}
	}
	matches, err := filepath.Glob(path + DefaultBackupSuffix + ".*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != keep {
		t.Fatalf("backup count = %d, want %d (%v)", len(matches), keep, matches)
	}
	info, err := os.Stat(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("backup mode = %v, want 0600", info.Mode().Perm())
	}
	targetInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if targetInfo.Mode().Perm() != 0o600 {
		t.Fatalf("target mode = %v, want 0600", targetInfo.Mode().Perm())
	}
}

func TestWriteWithBackup_noBackupWhenCreatingNewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fresh.json")
	if err := WriteWithBackup(path, []byte(`{"a":1}`), Options{}, BackupOptions{}); err != nil {
		t.Fatalf("WriteWithBackup: %v", err)
	}
	matches, err := filepath.Glob(path + DefaultBackupSuffix + ".*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected no backups for new file, got %v", matches)
	}
}
