//go:build windows

package desktop

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32                        = windows.NewLazySystemDLL("shell32.dll")
	ole32                          = windows.NewLazySystemDLL("ole32.dll")
	procILCreateFromPathW          = shell32.NewProc("ILCreateFromPathW")
	procILFree                     = shell32.NewProc("ILFree")
	procSHOpenFolderAndSelectItems = shell32.NewProc("SHOpenFolderAndSelectItems")
	procCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	procCoUninitialize             = ole32.NewProc("CoUninitialize")
)

const (
	coInitApartmentThreaded = 0x2
	rpcEChangedMode         = 0x80010106
)

type revealCOMError struct {
	hr uintptr
	op string
}

func (e *revealCOMError) Error() string {
	return fmt.Sprintf("reveal in file manager: %s (hr=%#x)", e.op, e.hr)
}

func revealWindowsExec(abs string) error {
	if err := revealWindowsShellAPI(abs); err != nil {
		var com *revealCOMError
		if errors.As(err, &com) && com.hr == rpcEChangedMode {
			return revealWindowsExplorerSelect(abs)
		}
		return err
	}
	return nil
}

func revealWindowsShellAPI(abs string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pathPtr, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return fmt.Errorf("reveal in file manager: %w", err)
	}
	hr, _, _ := procCoInitializeEx.Call(0, coInitApartmentThreaded)
	if int32(hr) < 0 {
		return &revealCOMError{hr: hr, op: "CoInitializeEx failed"}
	}
	if hr == 0 {
		defer procCoUninitialize.Call()
	}

	pidl, _, _ := procILCreateFromPathW.Call(uintptr(unsafe.Pointer(pathPtr)))
	if pidl == 0 {
		return fmt.Errorf("reveal in file manager: ILCreateFromPath failed")
	}
	defer procILFree.Call(pidl)

	ret, _, _ := procSHOpenFolderAndSelectItems.Call(pidl, 0, 0, 0)
	if int32(ret) < 0 {
		return &revealCOMError{hr: ret, op: "SHOpenFolderAndSelectItems failed"}
	}
	return nil
}

func revealWindowsExplorerSelect(abs string) error {
	arg := "/select," + abs
	cmd := exec.Command("explorer", arg)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("reveal in file manager: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
