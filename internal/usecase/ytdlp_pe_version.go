//go:build !windows

package usecase

import (
	"debug/pe"
	"encoding/binary"
	"os"
	"strings"
	"unicode/utf16"
)

const (
	peResourceTypeVersion = 16
	maxPEResourceDepth    = 8
	maxPEVersionBlobBytes = 1 << 20
)

func ytdlpPEFileAccepted(size int64, isDir bool) bool {
	return !isDir && size > 0
}

// localYTDLPFileVersionFromPE reads FileVersion / ProductVersion from a PE VERSIONINFO
// resource without executing the binary. Used on non-Windows hosts (Linux/Proton).
func localYTDLPFileVersionFromPE(exePath string) string {
	if exePath == "" {
		return ""
	}
	info, err := os.Stat(exePath)
	if err != nil || !ytdlpPEFileAccepted(info.Size(), info.IsDir()) {
		return ""
	}
	f, err := pe.Open(exePath)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	section := f.Section(".rsrc")
	if section == nil {
		return ""
	}
	data, err := section.Data()
	if err != nil || len(data) == 0 {
		return ""
	}
	blob := findPEVersionResource(data, section.VirtualAddress)
	if len(blob) == 0 {
		return ""
	}
	if v := versionStringFromVersionInfo(blob, "FileVersion"); v != "" {
		return v
	}
	return versionStringFromVersionInfo(blob, "ProductVersion")
}

func findPEVersionResource(rsrc []byte, sectionVA uint32) []byte {
	return findPEResourceByType(rsrc, rsrc, 0, peResourceTypeVersion, sectionVA)
}

func findPEResourceByType(rsrc, dir []byte, dirOff int, wantType uint32, sectionVA uint32) []byte {
	if dirOff < 0 || dirOff+16 > len(dir) {
		return nil
	}
	named := int(binary.LittleEndian.Uint16(dir[dirOff+12:]))
	ids := int(binary.LittleEndian.Uint16(dir[dirOff+14:]))
	entries := named + ids
	base := dirOff + 16
	for i := 0; i < entries; i++ {
		off := base + i*8
		if off+8 > len(dir) {
			return nil
		}
		name := binary.LittleEndian.Uint32(dir[off:])
		data := binary.LittleEndian.Uint32(dir[off+4:])
		id := name & 0x7fffffff
		isDir := data&0x80000000 != 0
		subOff := int(data & 0x7fffffff)
		if name&0x80000000 != 0 || id != wantType {
			continue
		}
		if isDir {
			if found := findPEResourceLeaf(rsrc, subOff, sectionVA, 1, map[int]struct{}{dirOff: {}}); len(found) > 0 {
				return found
			}
			continue
		}
		if leaf := readPEResourceData(rsrc, int(data), sectionVA); len(leaf) > 0 {
			return leaf
		}
	}
	return nil
}

func findPEResourceLeaf(rsrc []byte, dirOff int, sectionVA uint32, depth int, seen map[int]struct{}) []byte {
	if depth > maxPEResourceDepth || dirOff < 0 || dirOff+16 > len(rsrc) {
		return nil
	}
	if _, dup := seen[dirOff]; dup {
		return nil
	}
	seen[dirOff] = struct{}{}
	named := int(binary.LittleEndian.Uint16(rsrc[dirOff+12:]))
	ids := int(binary.LittleEndian.Uint16(rsrc[dirOff+14:]))
	entries := named + ids
	base := dirOff + 16
	for i := 0; i < entries; i++ {
		off := base + i*8
		if off+8 > len(rsrc) {
			return nil
		}
		data := binary.LittleEndian.Uint32(rsrc[off+4:])
		isDir := data&0x80000000 != 0
		subOff := int(data & 0x7fffffff)
		if isDir {
			if found := findPEResourceLeaf(rsrc, subOff, sectionVA, depth+1, seen); len(found) > 0 {
				return found
			}
			continue
		}
		if leaf := readPEResourceData(rsrc, int(data), sectionVA); len(leaf) > 0 {
			return leaf
		}
	}
	return nil
}

func readPEResourceData(rsrc []byte, entryOff int, sectionVA uint32) []byte {
	if entryOff < 0 || entryOff+16 > len(rsrc) {
		return nil
	}
	rva := binary.LittleEndian.Uint32(rsrc[entryOff:])
	size := binary.LittleEndian.Uint32(rsrc[entryOff+4:])
	if size == 0 || size > maxPEVersionBlobBytes {
		return nil
	}
	if rva < sectionVA {
		return nil
	}
	start := int(rva - sectionVA)
	end := start + int(size)
	if start < 0 || end > len(rsrc) {
		return nil
	}
	return rsrc[start:end]
}

// versionStringFromVersionInfo finds the first UTF-16 occurrence of key and treats
// it as a VERSIONINFO String szKey. A value that happens to contain the same
// text can match first; callers then get an empty or wrong version string.
func versionStringFromVersionInfo(blob []byte, key string) string {
	keyUTF16 := utf16.Encode([]rune(key))
	needle := utf16Bytes(keyUTF16)
	idx := indexBytes(blob, needle)
	if idx < 0 {
		return ""
	}
	// After the UTF-16 key and its NUL, values are DWORD-aligned.
	pos := idx + len(needle) + 2
	for pos%4 != 0 {
		pos++
	}
	if pos >= len(blob) {
		return ""
	}
	return readUTF16Z(blob[pos:])
}

func utf16Bytes(u []uint16) []byte {
	out := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(out[i*2:], v)
	}
	return out
}

func indexBytes(haystack, needle []byte) int {
	return strings.Index(string(haystack), string(needle))
}

func readUTF16Z(b []byte) string {
	if len(b) < 2 {
		return ""
	}
	u := make([]uint16, 0, 32)
	for i := 0; i+1 < len(b); i += 2 {
		v := binary.LittleEndian.Uint16(b[i:])
		if v == 0 {
			break
		}
		u = append(u, v)
		if len(u) > 64 {
			return ""
		}
	}
	s := strings.TrimSpace(string(utf16.Decode(u)))
	if s == "" {
		return ""
	}
	for _, r := range s {
		if r < 0x20 {
			return ""
		}
	}
	return s
}
