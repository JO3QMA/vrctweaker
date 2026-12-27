package singleinstance

import (
	"errors"
	"fmt"
	"syscall"
	"testing"
)

// alreadyExistsErrno matches Windows ERROR_ALREADY_EXISTS (183) so Linux CI can
// exercise the same errors.Is path used with windows.ERROR_ALREADY_EXISTS.
const alreadyExistsErrno = syscall.Errno(183)

func TestApplyMutexCreateResult(t *testing.T) {
	otherErr := errors.New("access denied")

	t.Run("success keeps handle", func(t *testing.T) {
		var closed []uintptr
		acquired, keep, err := applyMutexCreateResult(42, nil, alreadyExistsErrno, func(h uintptr) error {
			closed = append(closed, h)
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !acquired {
			t.Fatal("expected acquired")
		}
		if keep != 42 {
			t.Fatalf("keep handle = %d, want 42", keep)
		}
		if len(closed) != 0 {
			t.Fatalf("success should not close handle, closed=%v", closed)
		}
	})

	t.Run("already exists closes handle and reports busy", func(t *testing.T) {
		var closed []uintptr
		acquired, keep, err := applyMutexCreateResult(7, alreadyExistsErrno, alreadyExistsErrno, func(h uintptr) error {
			closed = append(closed, h)
			return nil
		})
		if err != nil {
			t.Fatalf("already exists must not be fatal: %v", err)
		}
		if acquired {
			t.Fatal("second instance must not acquire")
		}
		if keep != 0 {
			t.Fatalf("busy result should not keep handle, got %d", keep)
		}
		if len(closed) != 1 || closed[0] != 7 {
			t.Fatalf("expected close of handle 7, closed=%v", closed)
		}
	})

	t.Run("wrapped already exists is treated as busy", func(t *testing.T) {
		var closed []uintptr
		wrapped := fmt.Errorf("CreateMutex: %w", alreadyExistsErrno)
		acquired, _, err := applyMutexCreateResult(9, wrapped, alreadyExistsErrno, func(h uintptr) error {
			closed = append(closed, h)
			return nil
		})
		if err != nil {
			t.Fatalf("wrapped already exists must not be fatal: %v", err)
		}
		if acquired {
			t.Fatal("second instance must not acquire")
		}
		if len(closed) != 1 || closed[0] != 9 {
			t.Fatalf("expected close of handle 9, closed=%v", closed)
		}
	})

	t.Run("other error is returned", func(t *testing.T) {
		var closed []uintptr
		acquired, keep, err := applyMutexCreateResult(0, otherErr, alreadyExistsErrno, func(h uintptr) error {
			closed = append(closed, h)
			return nil
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, otherErr) {
			t.Fatalf("error should wrap original: %v", err)
		}
		if acquired {
			t.Fatal("failed create must not acquire")
		}
		if keep != 0 {
			t.Fatalf("failed create should not keep handle, got %d", keep)
		}
		if len(closed) != 0 {
			t.Fatalf("zero handle should not be closed, closed=%v", closed)
		}
	})

	t.Run("already exists with zero handle is failure", func(t *testing.T) {
		acquired, keep, err := applyMutexCreateResult(0, alreadyExistsErrno, alreadyExistsErrno, func(uintptr) error {
			t.Fatal("zero handle must not be closed")
			return nil
		})
		if err == nil {
			t.Fatal("expected error for already exists with empty handle")
		}
		if acquired || keep != 0 {
			t.Fatalf("acquired=%v keep=%d", acquired, keep)
		}
	})

	t.Run("other error with handle closes leaked mutex", func(t *testing.T) {
		var closed []uintptr
		acquired, keep, err := applyMutexCreateResult(21, otherErr, alreadyExistsErrno, func(h uintptr) error {
			closed = append(closed, h)
			return nil
		})
		if err == nil {
			t.Fatal("expected error")
		}
		if acquired || keep != 0 {
			t.Fatalf("acquired=%v keep=%d", acquired, keep)
		}
		if len(closed) != 1 || closed[0] != 21 {
			t.Fatalf("expected close of handle 21, closed=%v", closed)
		}
	})
}

func TestInterpretCreateEventResult(t *testing.T) {
	otherErr := errors.New("access denied")

	t.Run("success keeps handle", func(t *testing.T) {
		keep, err := interpretCreateEventResult(11, nil, alreadyExistsErrno)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if keep != 11 {
			t.Fatalf("keep handle = %d, want 11", keep)
		}
	})

	t.Run("already exists with handle keeps existing event", func(t *testing.T) {
		keep, err := interpretCreateEventResult(13, alreadyExistsErrno, alreadyExistsErrno)
		if err != nil {
			t.Fatalf("already exists with handle must succeed: %v", err)
		}
		if keep != 13 {
			t.Fatalf("keep handle = %d, want 13", keep)
		}
	})

	t.Run("wrapped already exists with handle keeps existing event", func(t *testing.T) {
		wrapped := fmt.Errorf("CreateEvent: %w", alreadyExistsErrno)
		keep, err := interpretCreateEventResult(15, wrapped, alreadyExistsErrno)
		if err != nil {
			t.Fatalf("wrapped already exists with handle must succeed: %v", err)
		}
		if keep != 15 {
			t.Fatalf("keep handle = %d, want 15", keep)
		}
	})

	t.Run("other error is returned", func(t *testing.T) {
		keep, err := interpretCreateEventResult(0, otherErr, alreadyExistsErrno)
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, otherErr) {
			t.Fatalf("error should wrap original: %v", err)
		}
		if keep != 0 {
			t.Fatalf("failed create should not keep handle, got %d", keep)
		}
	})

	t.Run("other error with handle is failure", func(t *testing.T) {
		keep, err := interpretCreateEventResult(17, otherErr, alreadyExistsErrno)
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, otherErr) {
			t.Fatalf("error should wrap original: %v", err)
		}
		if keep != 0 {
			t.Fatalf("failed create should not keep handle, got %d", keep)
		}
	})

	t.Run("already exists with zero handle is failure", func(t *testing.T) {
		keep, err := interpretCreateEventResult(0, alreadyExistsErrno, alreadyExistsErrno)
		if err == nil {
			t.Fatal("expected error for already exists with empty handle")
		}
		if keep != 0 {
			t.Fatalf("keep handle = %d, want 0", keep)
		}
	})

	t.Run("nil error with zero handle is failure", func(t *testing.T) {
		keep, err := interpretCreateEventResult(0, nil, alreadyExistsErrno)
		if err == nil {
			t.Fatal("expected error for empty handle")
		}
		if keep != 0 {
			t.Fatalf("keep handle = %d, want 0", keep)
		}
	})
}
