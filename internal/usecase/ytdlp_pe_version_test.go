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
