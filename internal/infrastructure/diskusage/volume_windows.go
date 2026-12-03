//go:build windows

package diskusage

import (
	"fmt"
	"syscall"
	"unsafe"
)

var modKernel32 = syscall.NewLazyDLL("kernel32.dll")
var procGetDiskFreeSpaceEx = modKernel32.NewProc("GetDiskFreeSpaceExW")

func volumeBytes(path string) (total, free int64, err error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, fmt.Errorf("path utf16: %w", err)
	}
	var freeBytes, totalBytes, totalFree int64
	r, _, e := procGetDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&freeBytes)),
		uintptr(unsafe.Pointer(&totalBytes)),
		uintptr(unsafe.Pointer(&totalFree)),
	)
	if r == 0 {
		if e != syscall.Errno(0) {
			return 0, 0, fmt.Errorf("GetDiskFreeSpaceEx: %w", e)
		}
		return 0, 0, fmt.Errorf("GetDiskFreeSpaceEx failed")
	}
	return totalBytes, freeBytes, nil
}
