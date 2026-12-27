//go:build !windows

package usecase

import (
	"os"
)

func unityTempJunctionSupported() bool { return false }

func inspectUnityTempPath(path string) (unityTempInspect, error) {
	return osUnityTempOps{}.inspect(path)
}

func (osUnityTempOps) inspect(path string) (unityTempInspect, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return unityTempInspect{}, nil
		}
		return unityTempInspect{}, err
	}
	out := unityTempInspect{
		exists:    true,
		isDir:     info.IsDir(),
		isReparse: info.Mode()&os.ModeSymlink != 0,
	}
	if out.isReparse {
		target, readErr := os.Readlink(path)
		if readErr == nil {
			out.target = target
			if st, statErr := os.Stat(path); statErr == nil && st.IsDir() {
				out.targetExist = true
			}
		}
	}
	return out, nil
}

func (osUnityTempOps) createJunction(string, string) error {
	return ErrUnityTempUnsupported
}

func (osUnityTempOps) removeJunction(string) error {
	return ErrUnityTempUnsupported
}
