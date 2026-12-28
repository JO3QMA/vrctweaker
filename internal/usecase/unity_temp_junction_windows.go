//go:build windows

package usecase

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func unityTempJunctionSupported() bool { return true }

func inspectUnityTempPath(path string) (unityTempInspect, error) {
	return osUnityTempOps{}.inspect(path)
}

func (osUnityTempOps) inspect(path string) (unityTempInspect, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return unityTempInspect{}, err
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		if err == windows.ERROR_FILE_NOT_FOUND || err == windows.ERROR_PATH_NOT_FOUND {
			return unityTempInspect{}, nil
		}
		return unityTempInspect{}, err
	}
	out := unityTempInspect{
		exists:    true,
		isDir:     attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0,
		isReparse: attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0,
	}
	if !out.isReparse {
		return out, nil
	}
	tag, target, readErr := readMountPointTarget(path)
	if readErr != nil {
		out.reparseTag = 0
		return out, nil
	}
	out.reparseTag = tag
	out.target = normalizeJunctionTarget(target)
	if tag == 0 || isUnityTempVolumeMountTarget(target) || isUnityTempVolumeMountTarget(out.target) {
		out.reparseTag = 0
		return out, nil
	}
	if out.target != "" {
		if st, statErr := os.Stat(out.target); statErr == nil && st.IsDir() {
			out.targetExist = true
		}
	}
	return out, nil
}

func (osUnityTempOps) createJunction(link, target string) error {
	if strings.TrimSpace(target) == "" {
		return fmt.Errorf("empty junction target")
	}
	if err := os.Mkdir(link, 0o755); err != nil {
		return err
	}
	if err := setMountPoint(link, target); err != nil {
		_ = os.Remove(link)
		return err
	}
	return nil
}

func (osUnityTempOps) removeJunction(link string) error {
	info, err := inspectUnityTempPath(link)
	if err != nil {
		return err
	}
	if !info.exists {
		return os.ErrNotExist
	}
	if !info.isReparse {
		return fmt.Errorf("not a reparse point")
	}
	if info.reparseTag != ioReparseTagMountPoint {
		return fmt.Errorf("not a junction")
	}
	// RemoveDirectory / os.Remove drops the reparse point only; the target tree is not walked.
	return os.Remove(link)
}

func setMountPoint(link, target string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	abs = filepath.Clean(abs)
	substitute := `\??\` + abs
	printName := abs

	subUTF := utf16.Encode([]rune(substitute))
	printUTF := utf16.Encode([]rune(printName))
	// PathBuffer: substitute + NUL + print + NUL
	pathWords := len(subUTF) + 1 + len(printUTF) + 1
	pathBytes := pathWords * 2
	// ReparseDataLength = 8 (four USHORT fields) + PathBuffer
	dataLen := 8 + pathBytes
	buf := make([]byte, 8+dataLen)
	binary.LittleEndian.PutUint32(buf[0:4], windows.IO_REPARSE_TAG_MOUNT_POINT)
	binary.LittleEndian.PutUint16(buf[4:6], uint16(dataLen))
	binary.LittleEndian.PutUint16(buf[6:8], 0)
	binary.LittleEndian.PutUint16(buf[8:10], 0)                          // SubstituteNameOffset
	binary.LittleEndian.PutUint16(buf[10:12], uint16(len(subUTF)*2))     // SubstituteNameLength
	binary.LittleEndian.PutUint16(buf[12:14], uint16((len(subUTF)+1)*2)) // PrintNameOffset
	binary.LittleEndian.PutUint16(buf[14:16], uint16(len(printUTF)*2))   // PrintNameLength
	off := 16
	for _, w := range subUTF {
		binary.LittleEndian.PutUint16(buf[off:off+2], w)
		off += 2
	}
	off += 2 // NUL
	for _, w := range printUTF {
		binary.LittleEndian.PutUint16(buf[off:off+2], w)
		off += 2
	}

	linkPtr, err := windows.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(
		linkPtr,
		windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)

	var returned uint32
	return windows.DeviceIoControl(
		h,
		windows.FSCTL_SET_REPARSE_POINT,
		&buf[0],
		uint32(len(buf)),
		nil,
		0,
		&returned,
		nil,
	)
}

func readMountPointTarget(path string) (uint32, string, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, "", err
	}
	h, err := windows.CreateFile(
		p,
		0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return 0, "", err
	}
	defer windows.CloseHandle(h)

	buf := make([]byte, windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE)
	var returned uint32
	if err := windows.DeviceIoControl(
		h,
		windows.FSCTL_GET_REPARSE_POINT,
		nil,
		0,
		&buf[0],
		uint32(len(buf)),
		&returned,
		nil,
	); err != nil {
		return 0, "", err
	}
	if returned < 16 || int(returned) > len(buf) {
		return 0, "", fmt.Errorf("short reparse buffer")
	}
	tag := binary.LittleEndian.Uint32(buf[0:4])
	if tag != windows.IO_REPARSE_TAG_MOUNT_POINT {
		return tag, "", nil
	}
	substOff := binary.LittleEndian.Uint16(buf[8:10])
	substLen := binary.LittleEndian.Uint16(buf[10:12])
	printOff := binary.LittleEndian.Uint16(buf[12:14])
	printLen := binary.LittleEndian.Uint16(buf[14:16])
	pathBuf := buf[16:returned]
	subst := decodeReparseUTF16(pathBuf, substOff, substLen)
	if isUnityTempVolumeMountTarget(subst) {
		// Volume mount point, not a directory junction; tag 0 so callers classify as other.
		return 0, strings.TrimSpace(subst), nil
	}
	name := subst
	if name == "" {
		name = decodeReparseUTF16(pathBuf, printOff, printLen)
	}
	return tag, name, nil
}

func decodeReparseUTF16(pathBuf []byte, off, length uint16) string {
	start := int(off)
	end := start + int(length)
	if start < 0 || end > len(pathBuf) || length%2 != 0 {
		return ""
	}
	words := make([]uint16, length/2)
	for i := 0; i < len(words); i++ {
		words[i] = binary.LittleEndian.Uint16(pathBuf[start+i*2 : start+i*2+2])
	}
	return string(utf16.Decode(words))
}

func normalizeJunctionTarget(target string) string {
	t := strings.TrimSpace(target)
	t = strings.TrimPrefix(t, `\??\`)
	t = strings.TrimPrefix(t, `\\?\`)
	return t
}
