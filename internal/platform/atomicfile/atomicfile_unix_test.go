//go:build unix

package atomicfile

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWrite_newFileRespectsProcessUmask(t *testing.T) {
	oldMask := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(oldMask) })

	path := filepath.Join(t.TempDir(), "config.json")
	if err := Write(path, []byte(`{"a":1}`), Options{}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode under umask 0077 = %04o, want 0600", info.Mode().Perm())
	}
}
