package usecase

import (
	"errors"
	"os"
	"path/filepath"
)

type osUnityTempOps struct{}

func newOSUnityTempOps() unityTempOps { return osUnityTempOps{} }

func (osUnityTempOps) mkdirAll(path string) error {
	return os.MkdirAll(path, 0o755)
}

func (osUnityTempOps) rename(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}

func (osUnityTempOps) remove(path string) error {
	return os.Remove(path)
}

func (osUnityTempOps) removeAllPlainDir(path string) error {
	info, err := inspectUnityTempPath(path)
	if err != nil {
		return err
	}
	if info.isReparse {
		return errors.New("refusing RemoveAll on reparse point")
	}
	if !info.exists {
		return nil
	}
	if !info.isDir {
		return os.Remove(path)
	}
	return removePlainDirNoFollow(path)
}

func removePlainDirNoFollow(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, e := range entries {
		child := filepath.Join(path, e.Name())
		info, inspErr := inspectUnityTempPath(child)
		if inspErr != nil {
			return inspErr
		}
		if info.isReparse || e.Type()&os.ModeSymlink != 0 {
			if err := os.Remove(child); err != nil {
				return err
			}
			continue
		}
		if info.isDir {
			if err := removePlainDirNoFollow(child); err != nil {
				return err
			}
			continue
		}
		if err := os.Remove(child); err != nil {
			return err
		}
	}
	return os.Remove(path)
}
