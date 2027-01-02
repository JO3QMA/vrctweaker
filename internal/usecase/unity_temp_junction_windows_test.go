//go:build windows

package usecase

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJunction_createInspectRemoveDoesNotDeleteTarget(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	ops := osUnityTempOps{}
	if err := ops.createJunction(link, target); err != nil {
		t.Fatalf("createJunction: %v", err)
	}
	info, err := ops.inspect(link)
	if err != nil {
		t.Fatal(err)
	}
	if !info.isReparse || info.reparseTag != ioReparseTagMountPoint {
		t.Fatalf("inspect = %+v", info)
	}
	kind, _ := classifyUnityTempInspect(info)
	if kind != UnityTempKindJunction {
		t.Fatalf("kind = %q", kind)
	}
	if err := ops.removeJunction(link); err != nil {
		t.Fatalf("removeJunction: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("target contents must remain: %v", err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("junction path should be gone")
	}
}

func TestWindowsJunction_createRefusesExistingPath(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Mkdir(link, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(link, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	ops := osUnityTempOps{}
	if err := ops.createJunction(link, target); err == nil {
		t.Fatal("expected error when link path already exists")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("existing directory must remain: %v", err)
	}
}

func TestWindowsJunction_removeAllPlainDirRefusesReparse(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	ops := osUnityTempOps{}
	if err := ops.createJunction(link, target); err != nil {
		t.Fatal(err)
	}
	if err := ops.removeAllPlainDir(link); err == nil {
		t.Fatal("expected refuse RemoveAll on junction")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("target contents must remain: %v", err)
	}
}
