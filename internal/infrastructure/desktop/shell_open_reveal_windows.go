//go:build windows

package desktop

import (
	"fmt"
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

const coInitApartmentThreaded = 0x2

func revealWindowsExec(abs string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pathPtr, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return fmt.Errorf("reveal in file manager: %w", err)
	}
	hr, _, _ := procCoInitializeEx.Call(0, coInitApartmentThreaded)
	if hr != 0 && hr != 1 { // S_OK or S_FALSE (already initialized)
		return fmt.Errorf("reveal in file manager: CoInitializeEx failed")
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
	if ret != 0 {
		return fmt.Errorf("reveal in file manager: SHOpenFolderAndSelectItems failed")
	}
	return nil
}
