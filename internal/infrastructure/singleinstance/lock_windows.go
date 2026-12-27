//go:build windows

package singleinstance

import (
	"fmt"
	"sync"

	"golang.org/x/sys/windows"
)

func closeWindowsHandle(handle uintptr) error {
	return windows.CloseHandle(windows.Handle(handle))
}

type winGuard struct {
	mutexName   string
	eventName   string
	windowTitle string
	mutex       windows.Handle
	event       windows.Handle
	listener    sync.WaitGroup
}

func newPlatformGuard(name, windowTitle string) platformGuard {
	return &winGuard{
		mutexName:   `Local\` + name + `_SingleInstance`,
		eventName:   `Local\` + name + `_Activate`,
		windowTitle: windowTitle,
	}
}

func (w *winGuard) acquire() (bool, error) {
	mutexName, err := windows.UTF16PtrFromString(w.mutexName)
	if err != nil {
		return false, fmt.Errorf("singleinstance mutex name: %w", err)
	}
	mutex, err := windows.CreateMutex(nil, true, mutexName)
	acquired, keepMutex, mutexErr := applyMutexCreateResult(uintptr(mutex), err, windows.ERROR_ALREADY_EXISTS, closeWindowsHandle)
	if mutexErr != nil {
		return false, mutexErr
	}
	if !acquired {
		return false, nil
	}
	mutex = windows.Handle(keepMutex)

	eventName, err := windows.UTF16PtrFromString(w.eventName)
	if err != nil {
		_ = windows.ReleaseMutex(mutex)
		_ = windows.CloseHandle(mutex)
		return false, fmt.Errorf("singleinstance event name: %w", err)
	}
	event, err := windows.CreateEvent(nil, 0, 0, eventName)
	keepEvent, eventErr := interpretCreateEventResult(uintptr(event), err, windows.ERROR_ALREADY_EXISTS)
	if eventErr != nil {
		if event != 0 {
			_ = windows.CloseHandle(event)
		}
		_ = windows.ReleaseMutex(mutex)
		_ = windows.CloseHandle(mutex)
		return false, eventErr
	}
	event = windows.Handle(keepEvent)

	w.mutex = mutex
	w.event = event
	return true, nil
}

func (w *winGuard) notifyExisting() error {
	if w.windowTitle == "" {
		return w.signalEvent()
	}

	hwnd, findErr := findMainWindow(w.windowTitle)
	var allowErr error
	if findErr == nil {
		allowErr = allowForegroundForWindow(hwnd)
	}

	signalErr := w.signalEvent()

	var nativeErr error
	if findErr != nil {
		nativeErr = findErr
	} else {
		nativeErr = forceForeground(hwnd)
		if nativeErr != nil && allowErr != nil {
			nativeErr = fmt.Errorf("%w; %w", allowErr, nativeErr)
		}
	}
	return combineNotifyExistingResults(signalErr, nativeErr)
}

func (w *winGuard) signalEvent() error {
	eventName, err := windows.UTF16PtrFromString(w.eventName)
	if err != nil {
		return err
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, eventName)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	if err := windows.SetEvent(event); err != nil {
		return err
	}
	return nil
}

func (w *winGuard) start(stop <-chan struct{}, dispatch func()) error {
	eventHandle := w.event
	if eventHandle == 0 {
		return nil
	}
	w.listener.Add(1)
	go func() {
		defer w.listener.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			status, err := windows.WaitForSingleObject(eventHandle, 200)
			if err != nil {
				return
			}
			switch status {
			case windows.WAIT_OBJECT_0:
				dispatch()
			case uint32(windows.WAIT_FAILED):
				return
			}
		}
	}()
	return nil
}

func (w *winGuard) release() {
	w.listener.Wait()
	if w.event != 0 {
		_ = windows.CloseHandle(w.event)
		w.event = 0
	}
	if w.mutex != 0 {
		_ = windows.ReleaseMutex(w.mutex)
		_ = windows.CloseHandle(w.mutex)
		w.mutex = 0
	}
}
