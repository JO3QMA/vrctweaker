package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"vrchat-tweaker/internal/domain/localplayermoderations"
)

const localPlayerModerationsBackupSuffix = ".vrctweaker.bak"

// LocalPlayerModerationsRepository reads and writes VRChat LocalPlayerModerations vrcset files.
type LocalPlayerModerationsRepository struct {
	dir string
}

// NewLocalPlayerModerationsRepository returns a repository for the given directory.
func NewLocalPlayerModerationsRepository(dir string) *LocalPlayerModerationsRepository {
	return &LocalPlayerModerationsRepository{dir: dir}
}

// Dir returns the configured directory path.
func (r *LocalPlayerModerationsRepository) Dir() string {
	return r.dir
}

// ListAccountFiles returns show-hide-user.vrcset files in the directory.
func (r *LocalPlayerModerationsRepository) ListAccountFiles() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if _, ok := localplayermoderations.AccountUserIDFromFileName(name); ok {
			names = append(names, name)
		}
	}
	return names, nil
}

// Read loads a file by account user id (not file name).
func (r *LocalPlayerModerationsRepository) Read(accountUserID string) (*localplayermoderations.File, error) {
	path, err := r.pathForAccount(accountUserID)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return localplayermoderations.ParseFile(data)
}

// Write replaces a vrcset file atomically after optional backup.
func (r *LocalPlayerModerationsRepository) Write(accountUserID string, file *localplayermoderations.File) error {
	path, err := r.pathForAccount(accountUserID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create moderations dir: %w", err)
	}
	data := localplayermoderations.SerializeFile(file)
	return writeLocalPlayerModerationsFile(path, data)
}

func (r *LocalPlayerModerationsRepository) pathForAccount(accountUserID string) (string, error) {
	id := strings.TrimSpace(accountUserID)
	if err := localplayermoderations.ValidateUserID(id); err != nil {
		return "", err
	}
	p := filepath.Join(r.dir, id+localplayermoderations.ShowHideFileSuffix)
	rel, err := filepath.Rel(r.dir, p)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", localplayermoderations.ErrInvalidUserID
	}
	return p, nil
}

func writeLocalPlayerModerationsFile(path string, data []byte) error {
	var existingMode os.FileMode
	if info, err := os.Stat(path); err == nil {
		existingMode = info.Mode()
		if err := backupLocalPlayerModerations(path); err != nil {
			return err
		}
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".lpm-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp moderations file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp moderations file: %w", err)
	}
	if existingMode != 0 {
		if err := tmp.Chmod(existingMode); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("chmod temp moderations file: %w", err)
		}
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp moderations file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace moderations file: %w", err)
	}
	return nil
}

func backupLocalPlayerModerations(path string) error {
	backup := path + localPlayerModerationsBackupSuffix + "." + time.Now().Format("20060102-150405")
	src, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open moderations file for backup: %w", err)
	}
	defer func() { _ = src.Close() }()
	srcInfo, err := src.Stat()
	if err != nil {
		return fmt.Errorf("stat moderations file for backup: %w", err)
	}
	mode := srcInfo.Mode() & os.ModePerm
	dst, err := os.OpenFile(backup, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return fmt.Errorf("create moderations backup: %w", err)
	}
	if _, err := dst.ReadFrom(src); err != nil {
		_ = dst.Close()
		return fmt.Errorf("write moderations backup: %w", err)
	}
	if err := dst.Close(); err != nil {
		return fmt.Errorf("close moderations backup: %w", err)
	}
	_ = os.Chtimes(backup, srcInfo.ModTime(), srcInfo.ModTime())
	return nil
}
