//go:build windows

package usecase

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

func isTransientLockErr(err error) bool {
	if err == nil || os.IsNotExist(err) || os.IsPermission(err) {
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == windows.ERROR_SHARING_VIOLATION || errno == windows.ERROR_LOCK_VIOLATION
	}
	return false
}
