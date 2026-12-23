// Package atomicfile provides atomic file replacement and rotating timestamped backups.
package atomicfile

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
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
	// DefaultFileMode is passed to os.OpenFile (before process umask) when creating a new file.
	DefaultFileMode os.FileMode = 0o644

	defaultTempPattern = ".vrctweaker-*.tmp"
	backupTimeLayout   = "20060102-150405.000000000"
	backupMaxAttempts  = 16
	tempMaxAttempts    = 16
)

// removeBackupFile is os.Remove; tests may stub it to simulate locked backups.
var removeBackupFile = os.Remove

// Options configures atomic file replacement.
type Options struct {
	// TempPattern is used to name the temporary file in the target's parent directory.
	// Defaults to ".vrctweaker-*.tmp" when empty.
	TempPattern string
	// DefaultMode is passed to os.OpenFile when the target file does not yet exist
	// (so the process umask applies, matching os.WriteFile).
	// Defaults to DefaultFileMode (0o644) when 0.
	// When the target already exists, its exact permission bits (including 0000) are preserved.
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

// resolveTargetPath validates path and resolves symlink targets so atomic
// replacement updates the linked file rather than replacing the symlink itself.
// Dangling symlinks return an error rather than replacing the symlink so an
// unmounted or temporarily missing external target is not silently clobbered.
func resolveTargetPath(path string) (string, error) {
	if err := validateTargetPath(path); err != nil {
		return "", err
	}
	linfo, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return path, nil
		}
		return "", err
	}
	if linfo.Mode()&os.ModeSymlink != 0 {
		resolved, evalErr := filepath.EvalSymlinks(path)
		if evalErr != nil {
			return "", fmt.Errorf("resolve symlink target for %s: %w", path, evalErr)
		}
		return resolved, nil
	}
	return path, nil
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
// When path is a symlink, the resolved target file is updated and the symlink is preserved.
// When the target already exists, its exact permission bits (including 0000) are preserved.
// When creating a new file, the temporary file is created with DefaultMode subject to process umask.
func Write(path string, data []byte, opts Options) error {
	target, err := resolveTargetPath(path)
	if err != nil {
		return err
	}
	return writeResolved(target, data, opts)
}

func writeResolved(target string, data []byte, opts Options) error {
	mode := opts.DefaultMode & os.ModePerm
	if mode == 0 {
		mode = DefaultFileMode
	}

	existing := false
	info, statErr := os.Stat(target)
	switch {
	case statErr == nil:
		if info.IsDir() {
			return fmt.Errorf("target path is a directory: %s", target)
		}
		mode = info.Mode() & os.ModePerm
		existing = true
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

	dir := filepath.Dir(target)
	var (
		tmp *os.File
		err error
	)
	if existing {
		tmp, err = os.CreateTemp(dir, pattern)
	} else {
		tmp, err = createTempFileWithMode(dir, pattern, mode)
	}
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
	if existing {
		if err := tmp.Chmod(mode); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("chmod temp file: %w", err)
		}
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := renameFn(tmpName, target); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}
	renamed = true
	return nil
}

func createTempFileWithMode(dir, pattern string, mode os.FileMode) (*os.File, error) {
	if strings.ContainsAny(pattern, `/\`) {
		return nil, fmt.Errorf("invalid temp pattern %q", pattern)
	}
	prefix, suffix := pattern, ""
	if idx := strings.LastIndexByte(pattern, '*'); idx >= 0 {
		prefix = pattern[:idx]
		suffix = pattern[idx+1:]
	}
	var rnd [8]byte
	for attempt := 0; attempt < tempMaxAttempts; attempt++ {
		if _, err := rand.Read(rnd[:]); err != nil {
			return nil, err
		}
		name := filepath.Join(dir, prefix+hex.EncodeToString(rnd[:])+suffix)
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, mode)
		if err == nil {
			return f, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return nil, err
	}
	return nil, errors.New("exhausted attempts creating temp file")
}

// Backup creates a unique timestamped copy of an existing regular file beside it,
// preserving permission bits. Preserving modification time and pruning older
// generations are best-effort: once the backup copy is written and closed, errors
// from Chtimes or pruning are logged and do not fail Backup or WriteWithBackup.
func Backup(path string, opts BackupOptions) (string, error) {
	target, err := resolveTargetPath(path)
	if err != nil {
		return "", err
	}
	return backupResolved(target, opts)
}

func backupResolved(target string, opts BackupOptions) (string, error) {
	suffix, keep := resolveBackupOptions(opts)

	src, err := os.Open(target)
	if err != nil {
		return "", fmt.Errorf("open file for backup: %w", err)
	}
	defer func() { _ = src.Close() }()

	srcInfo, err := src.Stat()
	if err != nil {
		return "", fmt.Errorf("stat file for backup: %w", err)
	}
	if srcInfo.IsDir() {
		return "", fmt.Errorf("cannot backup directory: %s", target)
	}

	mode := srcInfo.Mode() & os.ModePerm

	dst, backupPath, err := createUniqueBackupFile(target, suffix, 0o600)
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
	if err := dst.Chmod(mode); err != nil {
		_ = dst.Close()
		return "", fmt.Errorf("chmod backup file: %w", err)
	}
	if err := dst.Close(); err != nil {
		return "", fmt.Errorf("close backup file: %w", err)
	}
	committed = true
	if chtimesErr := os.Chtimes(backupPath, srcInfo.ModTime(), srcInfo.ModTime()); chtimesErr != nil {
		log.Printf("atomicfile: preserve mtime for backup %s: %v", backupPath, chtimesErr)
	}

	if pruneErr := pruneBackups(target, suffix, keep); pruneErr != nil {
		log.Printf("atomicfile: prune backups for %s: %v", target, pruneErr)
	}
	return backupPath, nil
}

// WriteWithBackup creates a rotating backup when path already exists, then replaces path atomically.
// When path is a symlink, both backup and replacement operate on the resolved target file.
func WriteWithBackup(path string, data []byte, writeOpts Options, backupOpts BackupOptions) error {
	target, err := resolveTargetPath(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	switch {
	case err == nil:
		if info.IsDir() {
			return fmt.Errorf("target path is a directory: %s", target)
		}
		if _, bErr := backupResolved(target, backupOpts); bErr != nil {
			return bErr
		}
	case errors.Is(err, os.ErrNotExist):
		if writeOpts.RequireExisting {
			return err
		}
	default:
		return err
	}
	return writeResolved(target, data, writeOpts)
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
	var errs []error
	for _, old := range matches[:len(matches)-keep] {
		if err := removeBackupFile(old); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("remove old backup %s: %w", filepath.Base(old), err))
		}
	}
	return errors.Join(errs...)
}
