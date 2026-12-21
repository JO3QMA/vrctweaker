package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vrchat-tweaker/internal/domain/localplayermoderations"
	"vrchat-tweaker/internal/platform/atomicfile"
)

const (
	localPlayerModerationsBackupSuffix = atomicfile.DefaultBackupSuffix
	localPlayerModerationsBackupKeep   = atomicfile.DefaultBackupKeep
)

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

// Write replaces a vrcset file atomically after optional rotating backup.
func (r *LocalPlayerModerationsRepository) Write(accountUserID string, file *localplayermoderations.File) error {
	path, err := r.pathForAccount(accountUserID)
	if err != nil {
		return err
	}
	if mkErr := os.MkdirAll(filepath.Dir(path), 0o755); mkErr != nil {
		return fmt.Errorf("create moderations dir: %w", mkErr)
	}
	data, err := localplayermoderations.SerializeFile(file)
	if err != nil {
		return err
	}
	return atomicfile.WriteWithBackup(
		path,
		data,
		atomicfile.Options{
			TempPattern: ".lpm-*.tmp",
			DefaultMode: 0o600,
		},
		atomicfile.BackupOptions{
			Suffix: localPlayerModerationsBackupSuffix,
			Keep:   localPlayerModerationsBackupKeep,
		},
	)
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
