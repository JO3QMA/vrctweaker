//go:build !windows

package usecase

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestVersionStringFromVersionInfo_readsFileVersion(t *testing.T) {
	blob := utf16VersionBlob("FileVersion", "2026.07.04")
	got := versionStringFromVersionInfo(blob, "FileVersion")
	if got != "2026.07.04" {
		t.Fatalf("got %q", got)
	}
}

func TestFindPEVersionResource_cyclicDirectoryReturnsEmpty(t *testing.T) {
	rsrc := make([]byte, 32)
	// One ID entry for RT_VERSION that points back at this same directory.
	binary.LittleEndian.PutUint16(rsrc[14:], 1)
	binary.LittleEndian.PutUint32(rsrc[16:], peResourceTypeVersion)
	binary.LittleEndian.PutUint32(rsrc[20:], 0x80000000)
	if got := findPEVersionResource(rsrc, 0); len(got) != 0 {
		t.Fatalf("cyclic resource directory should return empty, got %d bytes", len(got))
	}
}

func TestYTDLPPEFileAccepted_officialSize(t *testing.T) {
	if !ytdlpPEFileAccepted(16<<20, false) {
		t.Fatal("official yt-dlp.exe is larger than 4 MiB and must still be read")
	}
	if ytdlpPEFileAccepted(0, false) || ytdlpPEFileAccepted(16<<20, true) {
		t.Fatal("empty files and directories are not version sources")
	}
}

func TestVersionStringFromVersionInfo_missingKey(t *testing.T) {
	blob := utf16VersionBlob("ProductVersion", "1.2.3")
	if got := versionStringFromVersionInfo(blob, "FileVersion"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func utf16VersionBlob(key, value string) []byte {
	var out []byte
	appendUTF16 := func(s string) {
		for _, u := range utf16.Encode([]rune(s)) {
			var b [2]byte
			binary.LittleEndian.PutUint16(b[:], u)
			out = append(out, b[:]...)
		}
		out = append(out, 0, 0)
	}
	appendUTF16(key)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	appendUTF16(value)
	return out
}
