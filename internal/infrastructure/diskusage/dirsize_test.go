package diskusage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirSize(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.bin"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.bin"), []byte("1234567890"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := DirSize(root)
	if err != nil {
		t.Fatalf("DirSize: %v", err)
	}
	if got != 15 {
		t.Fatalf("size %d want 15", got)
	}
}

func TestDirSize_missing(t *testing.T) {
	t.Parallel()
	_, err := DirSize(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !os.IsNotExist(err) {
		t.Fatalf("err %v", err)
	}
}
