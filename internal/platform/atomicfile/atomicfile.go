// Package atomicfile provides atomic file replacement and rotating timestamped backups.
package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// DefaultBackupSuffix is appended before the timestamp segment on backup files.
	DefaultBackupSuffix = ".vrctweaker.bak"
	// DefaultBackupKeep is the default number of timestamped backup generations retained.
	DefaultBackupKeep = 10
	// DefaultFileMode is applied when creating a new file whose target does not yet exist.
	DefaultFileMode os.FileMode = 0o644

	defaultTempPattern = ".vrctweaker-*.tmp"
	backupTimeLayout   = "20060102-150405.000000000"
	backupMaxAttempts  = 16
)

// Options configures atomic file replacement.
type Options struct {
	// TempPattern is passed to os.CreateTemp in the target's parent directory.
	// Defaults to ".vrctweaker-*.tmp" when empty.
	TempPattern string
	// DefaultMode is used when the target file does not yet exist.
	// Defaults to DefaultFileMode (0o644) when 0.
	// When the target already exists, its permission bits are preserved.
	DefaultMode os.FileMode
	// RequireExisting fails if the target file does not already exist.
	RequireExisting bool
	// Rename overrides os.Rename when non-nil (intended for tests).
	Rename func(oldpath, newpath string) error
}

// BackupOptions configures timestamped rotating backups.
type BackupOptions struct {
	// Suffix is appended before ".<timestamp>". Defaults to DefaultBackupSuffix.
	Suffix string
	// Keep is the maximum number of backups retained. Defaults to DefaultBackupKeep when <= 0.
	Keep int
}

func validateTargetPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("target path is empty")
	}
	if strings.ContainsAny(path, "\n\r") {
		return errors.New("target path must not contain line breaks")
	}
	return nil
}

func resolveBackupOptions(opts BackupOptions) (suffix string, keep int) {
	suffix = opts.Suffix
	if suffix == "" {
		suffix = DefaultBackupSuffix
	}
	keep = opts.Keep
	if keep <= 0 {
		keep = DefaultBackupKeep
	}
	return suffix, keep
}

// Write replaces path atomically via a temporary file in the same directory.
// When path already exists, its permission bits are preserved.
func Write(path string, data []byte, opts Options) error {
	if err := validateTargetPath(path); err != nil {
		return err
	}

	mode := opts.DefaultMode & os.ModePerm
	if mode == 0 {
		mode = DefaultFileMode
	}

	info, statErr := os.Stat(path)
	switch {
	case statErr == nil:
		if info.IsDir() {
			return fmt.Errorf("target path is a directory: %s", path)
		}
		if existing := info.Mode() & os.ModePerm; existing != 0 {
			mode = existing
		}
	case errors.Is(statErr, os.ErrNotExist):
		if opts.RequireExisting {
			return statErr
		}
	default:
		return statErr
	}

	pattern := opts.TempPattern
	if pattern == "" {
		pattern = defaultTempPattern
	}
	renameFn := opts.Rename
	if renameFn == nil {
		renameFn = os.Rename
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := renameFn(tmpName, path); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}
	renamed = true
	return nil
}

// Backup creates a unique timestamped copy of an existing regular file beside it,
// preserving permission bits and modification time, and prunes older generations.
func Backup(path string, opts BackupOptions) (string, error) {
	if err := validateTargetPath(path); err != nil {
		return "", err
	}
	suffix, keep := resolveBackupOptions(opts)

	src, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file for backup: %w", err)
	}
	defer func() { _ = src.Close() }()

	srcInfo, err := src.Stat()
	if err != nil {
		return "", fmt.Errorf("stat file for backup: %w", err)
	}
	if srcInfo.IsDir() {
		return "", fmt.Errorf("cannot backup directory: %s", path)
	}

	mode := srcInfo.Mode() & os.ModePerm
	if mode == 0 {
		mode = DefaultFileMode
	}

	dst, backupPath, err := createUniqueBackupFile(path, suffix, mode)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(backupPath)
		}
	}()

	if _, err := dst.ReadFrom(src); err != nil {
		_ = dst.Close()
		return "", fmt.Errorf("write backup file: %w", err)
	}
	if err := dst.Close(); err != nil {
		return "", fmt.Errorf("close backup file: %w", err)
	}
	committed = true
	_ = os.Chtimes(backupPath, srcInfo.ModTime(), srcInfo.ModTime())

	if err := pruneBackups(path, suffix, keep); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

// WriteWithBackup creates a rotating backup when path already exists, then replaces path atomically.
func WriteWithBackup(path string, data []byte, writeOpts Options, backupOpts BackupOptions) error {
	if err := validateTargetPath(path); err != nil {
		return err
	}
	info, err := os.Stat(path)
	switch {
	case err == nil:
		if info.IsDir() {
			return fmt.Errorf("target path is a directory: %s", path)
		}
		if _, bErr := Backup(path, backupOpts); bErr != nil {
			return bErr
		}
	case errors.Is(err, os.ErrNotExist):
		if writeOpts.RequireExisting {
			return err
		}
	default:
		return err
	}
	return Write(path, data, writeOpts)
}

func createUniqueBackupFile(path, suffix string, mode os.FileMode) (*os.File, string, error) {
	prefix := path + suffix + "."
	now := time.Now()
	for attempt := 0; attempt < backupMaxAttempts; attempt++ {
		ts := now.Add(time.Duration(attempt) * time.Nanosecond)
		candidate := prefix + ts.Format(backupTimeLayout)
		f, err := os.OpenFile(candidate, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err == nil {
			return f, candidate, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return nil, "", fmt.Errorf("create backup file: %w", err)
	}
	return nil, "", errors.New("create unique backup file name: exhausted attempts")
}

func pruneBackups(path, suffix string, keep int) error {
	if keep <= 0 {
		return nil
	}
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	prefix := base + suffix + "."
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}
	var matches []string
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		if strings.HasPrefix(ent.Name(), prefix) {
			matches = append(matches, filepath.Join(dir, ent.Name()))
		}
	}
	if len(matches) <= keep {
		return nil
	}
	sort.Strings(matches)
	for _, old := range matches[:len(matches)-keep] {
		if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove old backup: %w", err)
		}
	}
	return nil
}
