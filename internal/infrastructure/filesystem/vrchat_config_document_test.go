package filesystem

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/platform/atomicfile"
)

func TestVRChatConfigFileRepository_WriteConfigDocument_BackupAndPreservesMode(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(path, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := NewVRChatConfigFileRepository(path)
	doc := map[string]json.RawMessage{
		"b": json.RawMessage(`2`),
	}
	if err := repo.WriteConfigDocument(doc); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(path + atomicfile.DefaultBackupSuffix + ".*")
	if err != nil {
		t.Fatalf("glob backup: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("want 1 rotating backup, got %d (%v)", len(matches), matches)
	}
	bdata, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if string(bdata) != `{"a":1}` {
		t.Errorf("backup content: %s", bdata)
	}
	binfo, err := os.Stat(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if binfo.Mode().Perm() != 0o600 {
		t.Errorf("backup mode: %v", binfo.Mode().Perm())
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode: %v", info.Mode().Perm())
	}
	read, err := repo.ReadConfigDocument()
	if err != nil {
		t.Fatal(err)
	}
	if string(read["b"]) != "2" {
		t.Errorf("doc: %v", read)
	}
}

func TestVRChatConfigFileRepository_ReadConfigDocument_PreservesUnknown(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	payload := `{"custom": {"x": 1}, "ps_max_particles": 5}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := NewVRChatConfigFileRepository(path)
	doc, err := repo.ReadConfigDocument()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["custom"]; !ok {
		t.Fatalf("custom missing: %v", doc)
	}
}
