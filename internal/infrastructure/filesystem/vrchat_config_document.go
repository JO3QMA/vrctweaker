package filesystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"vrchat-tweaker/internal/platform/atomicfile"
)

// ReadConfigDocument unmarshals config.json into a string-keyed map, preserving unknown keys.
func (r *VRChatConfigFileRepository) ReadConfigDocument() (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config.json does not exist: %w", err)
		}
		return nil, fmt.Errorf("failed to read config.json: %w", err)
	}
	if len(data) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse config.json: %w", err)
	}
	if doc == nil {
		doc = map[string]json.RawMessage{}
	}
	return doc, nil
}

// WriteConfigDocument writes doc with rotating backup and atomic replace.
func (r *VRChatConfigFileRepository) WriteConfigDocument(doc map[string]json.RawMessage) error {
	if doc == nil {
		doc = map[string]json.RawMessage{}
	}
	data, err := json.MarshalIndent(doc, "", "\t")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	if err := atomicfile.WriteWithBackup(
		r.path,
		data,
		atomicfile.Options{TempPattern: ".vrchat-config-*.tmp"},
		atomicfile.BackupOptions{},
	); err != nil {
		return fmt.Errorf("replace config.json: %w", err)
	}
	return nil
}
