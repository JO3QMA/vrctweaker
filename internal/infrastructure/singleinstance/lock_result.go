package singleinstance

import (
	"errors"
	"fmt"
)

// applyMutexCreateResult classifies CreateMutex results without depending on
// Windows APIs, so Linux CI can cover ERROR_ALREADY_EXISTS handling.
// alreadyExists is windows.ERROR_ALREADY_EXISTS on Windows.
// When the named mutex already exists and handle is non-zero, closeHandle is
// invoked and the caller should treat the lock as busy: (false, 0, nil).
func applyMutexCreateResult(handle uintptr, err, alreadyExists error, closeHandle func(uintptr) error) (acquired bool, keep uintptr, retErr error) {
	if isAlreadyExists(err, alreadyExists) {
		if handle == 0 {
			return false, 0, fmt.Errorf("singleinstance CreateMutex: %w", err)
		}
		if closeHandle != nil {
			_ = closeHandle(handle)
		}
		return false, 0, nil
	}
	if err != nil {
		if handle != 0 && closeHandle != nil {
			_ = closeHandle(handle)
		}
		return false, 0, fmt.Errorf("singleinstance CreateMutex: %w", err)
	}
	if handle == 0 {
		return false, 0, errors.New("singleinstance CreateMutex: empty handle")
	}
	return true, handle, nil
}

// interpretCreateEventResult classifies CreateEvent results.
// ERROR_ALREADY_EXISTS with a non-zero handle means the existing event can be used.
// A zero handle is always failure.
func interpretCreateEventResult(handle uintptr, err, alreadyExists error) (keep uintptr, retErr error) {
	if handle == 0 {
		if err != nil {
			return 0, fmt.Errorf("singleinstance CreateEvent: %w", err)
		}
		return 0, errors.New("singleinstance CreateEvent: empty handle")
	}
	if err != nil && !isAlreadyExists(err, alreadyExists) {
		return 0, fmt.Errorf("singleinstance CreateEvent: %w", err)
	}
	return handle, nil
}

func isAlreadyExists(err, alreadyExists error) bool {
	return err != nil && alreadyExists != nil && errors.Is(err, alreadyExists)
}
