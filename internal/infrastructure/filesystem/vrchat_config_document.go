package filesystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

// WriteConfigDocument writes doc with backup and atomic replace.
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
	var existingMode os.FileMode
	if info, statErr := os.Stat(r.path); statErr == nil {
		existingMode = info.Mode()
		if err := backupConfigFile(r.path); err != nil {
			return err
		}
	}
	return atomicWriteConfig(r.path, data, existingMode)
}

func backupConfigFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("backup read config.json: %w", err)
	}
	backupPath := path + ".bak"
	if err := os.WriteFile(backupPath, data, 0o644); err != nil {
		return fmt.Errorf("backup write config.json: %w", err)
	}
	return nil
}

func atomicWriteConfig(path string, data []byte, existingMode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".vrchat-config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	mode := existingMode
	if mode == 0 {
		mode = 0o644
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp config: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		// Windows may need remove first; try replace.
		if remErr := os.Remove(path); remErr != nil && !os.IsNotExist(remErr) {
			return fmt.Errorf("replace config.json: %w", err)
		}
		if err2 := os.Rename(tmpName, path); err2 != nil {
			return fmt.Errorf("replace config.json: %w", err2)
		}
	}
	cleanup = false
	return nil
}
