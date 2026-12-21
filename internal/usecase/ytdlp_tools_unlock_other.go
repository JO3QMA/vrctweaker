//go:build !windows

package usecase

func isTransientLockErr(_ error) bool {
	return false
}
