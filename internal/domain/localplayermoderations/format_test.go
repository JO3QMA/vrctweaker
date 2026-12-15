package localplayermoderations

import (
	"bytes"
	"strings"
	"testing"
)

const sampleUser = "usr_11111111-2222-3333-4444-555555555555"

func padKey(key string) string {
	if len(key) > keyFieldWidth {
		key = key[:keyFieldWidth]
	}
	return key + strings.Repeat(" ", keyFieldWidth-len(key))
}

func TestParseSerialize_roundTripCRLF(t *testing.T) {
	line := padKey(sampleUser) + ValueHideAvatar + "\r\n"
	line2 := padKey("usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee") + ValueShowAvatar + "\r\n"
	orig := []byte(line + line2)

	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(f.Lines) != 2 || f.Lines[0].Entry == nil || f.Lines[1].Entry == nil {
		t.Fatalf("lines: %+v", f.Lines)
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("round trip mismatch\ngot:  %q\nwant: %q", got, orig)
	}
}

func TestParse_unknownValuePreservedViaRaw(t *testing.T) {
	line := padKey(sampleUser) + "999" + "\r\n"
	orig := []byte(line)
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(f.Lines) != 1 || f.Lines[0].Entry == nil {
		t.Fatalf("expected parsed entry with unknown value")
	}
	if f.Lines[0].Entry.Value != "999" {
		t.Fatalf("value %q", f.Lines[0].Entry.Value)
	}
	if StateKind(f.Lines[0].Entry.Value) != "unknown" {
		t.Fatal("state should be unknown")
	}
}

func TestParse_malformedLineRoundTrip(t *testing.T) {
	orig := []byte("not-a-valid-line\n")
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("got %q want %q", got, orig)
	}
}

func TestParse_LFOnlyEnding(t *testing.T) {
	line := padKey(sampleUser) + ValueShowAvatar + "\n"
	orig := []byte(line)
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("LF round trip: got %q want %q", got, orig)
	}
}

func TestParse_unserializableKeyStaysRawRoundTrip(t *testing.T) {
	// 67-byte body with interior space in key — must not become Entry (would fail ValidateUserID on save).
	key := "bad key" + strings.Repeat("x", 64-len("bad key"))
	if len(key) != keyFieldWidth {
		t.Fatalf("key width %d", len(key))
	}
	orig := []byte(key + ValueHideAvatar + "\r\n")
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(f.Lines) != 1 || f.Lines[0].Raw == nil {
		t.Fatal("expected raw line for unvalidatable key")
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("round trip: got %q want %q", got, orig)
	}
}

func TestParseSerialize_parseThenSaveWithoutError(t *testing.T) {
	line := padKey(sampleUser) + ValueHideAvatar + "\r\n"
	unknown := padKey("usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee") + "999\r\n"
	orig := append([]byte(line), unknown...)
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("mismatch got %q want %q", got, orig)
	}
}

func TestSerializeFile_invalidEntryReturnsError(t *testing.T) {
	f := &File{Lines: []Line{{
		Entry: &Entry{UserID: strings.Repeat("a", 65), Value: ValueHideAvatar},
	}}}
	if _, err := SerializeFile(f); err == nil {
		t.Fatal("expected serialize error for invalid user id")
	}
}

func TestParse_BOM(t *testing.T) {
	line := padKey(sampleUser) + ValueHideAvatar + "\r\n"
	orig := append([]byte{0xEF, 0xBB, 0xBF}, line...)
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if !f.UTF8BOM {
		t.Fatal("expected BOM flag")
	}
	got, err := SerializeFile(f)
	if err != nil {
		t.Fatalf("SerializeFile: %v", err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatalf("BOM round trip: got %q want %q", got, orig)
	}
}

func TestParse_keyLongerThan64IsRaw(t *testing.T) {
	longKey := strings.Repeat("a", 65)
	orig := []byte(longKey + "004\r\n")
	f, err := ParseFile(orig)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(f.Lines) != 1 || f.Lines[0].Raw == nil {
		t.Fatal("expected raw line")
	}
}

func TestAccountUserIDFromFileName(t *testing.T) {
	id, ok := AccountUserIDFromFileName(sampleUser + ShowHideFileSuffix)
	if !ok || id != sampleUser {
		t.Fatalf("got %q ok=%v", id, ok)
	}
	_, ok = AccountUserIDFromFileName("other.vrcset")
	if ok {
		t.Fatal("expected false")
	}
}

func TestValidateUserID(t *testing.T) {
	if err := ValidateUserID(sampleUser); err != nil {
		t.Fatal(err)
	}
	if err := ValidateUserID(" " + sampleUser); err == nil {
		t.Fatal("expected error for leading space without trim")
	}
	if err := ValidateUserID("bad id"); err == nil {
		t.Fatal("expected error for space")
	}
	if err := ValidateUserID("bad\nid"); err == nil {
		t.Fatal("expected error for newline")
	}
	if err := ValidateUserID("../evil"); err == nil {
		t.Fatal("expected error for traversal")
	}
	if err := ValidateUserID(strings.Repeat("a", 65)); err == nil {
		t.Fatal("expected error for length")
	}
}

func TestValidateRawValue(t *testing.T) {
	if err := ValidateRawValue("999"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRawValue("99"); err == nil {
		t.Fatal("expected invalid length")
	}
	if err := ValidateRawValue("00a"); err == nil {
		t.Fatal("expected non-digit")
	}
}
