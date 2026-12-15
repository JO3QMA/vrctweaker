// Package localplayermoderations implements VRChat LocalPlayerModerations vrcset line format.
// See https://docs.vrchat.com/docs/local-vrchat-storage (004 = Hide Avatar, 005 = Show Avatar).
package localplayermoderations

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	keyFieldWidth = 64
	valueWidth    = 3
	lineBodyWidth = keyFieldWidth + valueWidth

	ValueHideAvatar = "004"
	ValueShowAvatar = "005"

	ShowHideFileSuffix = "-show-hide-user.vrcset"
)

var (
	ErrInvalidUserID = errors.New("local player moderation user id invalid")
	ErrInvalidValue  = errors.New("local player moderation value invalid")
)

// Entry is a parsed show/hide row (known VRChat format).
type Entry struct {
	UserID string
	Value  string // three decimal digits
}

// StateKind classifies a parsed value for UI.
func StateKind(value string) string {
	switch value {
	case ValueHideAvatar:
		return "hide"
	case ValueShowAvatar:
		return "show"
	default:
		return "unknown"
	}
}

// RawLine preserves a file line byte-for-byte (including line ending).
type RawLine struct {
	Bytes []byte
}

// Line is either a parsed Entry or opaque raw bytes.
type Line struct {
	Entry *Entry
	Raw   *RawLine
	// Ending is the line terminator for Entry lines (e.g. "\r\n" or "\n"). Nil defaults to CRLF on serialize.
	Ending []byte
}

// File is an ordered sequence of lines.
type File struct {
	UTF8BOM bool
	Lines   []Line
}

// ParseFile splits data into lines and parses known 67-byte bodies before CRLF or LF endings.
func ParseFile(data []byte) (*File, error) {
	out := &File{}
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		out.UTF8BOM = true
		data = data[3:]
	}
	parsed, err := parseLineChunks(splitLinesOnly(data))
	if err != nil {
		return nil, err
	}
	out.Lines = parsed.Lines
	return out, nil
}

func splitLinesOnly(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			end := i
			if end > start && data[end-1] == '\r' {
				chunk := data[start : i+1]
				lines = append(lines, append([]byte(nil), chunk...))
				start = i + 1
				continue
			}
			chunk := data[start : i+1]
			lines = append(lines, append([]byte(nil), chunk...))
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, append([]byte(nil), data[start:]...))
	}
	return lines
}

func parseLineChunks(chunks [][]byte) (*File, error) {
	out := &File{}
	for _, chunk := range chunks {
		if len(chunk) == 0 {
			out.Lines = append(out.Lines, Line{Raw: &RawLine{Bytes: chunk}})
			continue
		}
		body, ending, ok := lineBodyAndEnding(chunk)
		if !ok {
			out.Lines = append(out.Lines, Line{Raw: &RawLine{Bytes: append([]byte(nil), chunk...)}})
			continue
		}
		if ent, ok := parseBody(body); ok {
			entCopy := ent
			endCopy := append([]byte(nil), ending...)
			out.Lines = append(out.Lines, Line{Entry: &entCopy, Ending: endCopy})
			continue
		}
		out.Lines = append(out.Lines, Line{Raw: &RawLine{Bytes: append([]byte(nil), chunk...)}})
	}
	return out, nil
}

func lineBodyAndEnding(chunk []byte) (body, ending []byte, ok bool) {
	if len(chunk) >= 2 && chunk[len(chunk)-2] == '\r' && chunk[len(chunk)-1] == '\n' {
		return chunk[:len(chunk)-2], chunk[len(chunk)-2:], true
	}
	if len(chunk) >= 1 && chunk[len(chunk)-1] == '\n' {
		return chunk[:len(chunk)-1], chunk[len(chunk)-1:], true
	}
	return chunk, nil, true
}

func parseBody(body []byte) (Entry, bool) {
	if len(body) != lineBodyWidth {
		return Entry{}, false
	}
	value := string(body[keyFieldWidth:])
	if !isThreeDigits(value) {
		return Entry{}, false
	}
	keyField := body[:keyFieldWidth]
	if bytes.IndexByte(keyField, '\n') >= 0 || bytes.IndexByte(keyField, '\r') >= 0 {
		return Entry{}, false
	}
	userID := strings.TrimRight(string(keyField), " ")
	if userID == "" || !utf8.ValidString(userID) {
		return Entry{}, false
	}
	if err := ValidateUserID(userID); err != nil {
		return Entry{}, false
	}
	return Entry{UserID: userID, Value: value}, true
}

func isThreeDigits(s string) bool {
	if len(s) != valueWidth {
		return false
	}
	for i := 0; i < valueWidth; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// SerializeFile writes lines in order. Parsed entries preserve stored line endings when known.
func SerializeFile(f *File) ([]byte, error) {
	if f == nil {
		return nil, nil
	}
	var buf bytes.Buffer
	if f.UTF8BOM {
		buf.Write([]byte{0xEF, 0xBB, 0xBF})
	}
	for _, ln := range f.Lines {
		switch {
		case ln.Raw != nil:
			buf.Write(ln.Raw.Bytes)
		case ln.Entry != nil:
			ser, err := serializeEntry(*ln.Entry, ln.Ending)
			if err != nil {
				return nil, fmt.Errorf("serialize entry %q: %w", ln.Entry.UserID, err)
			}
			buf.Write(ser)
		}
	}
	return buf.Bytes(), nil
}

func serializeEntry(e Entry, ending []byte) ([]byte, error) {
	if err := ValidateUserID(e.UserID); err != nil {
		return nil, err
	}
	if !isThreeDigits(e.Value) {
		return nil, ErrInvalidValue
	}
	keyBytes := []byte(e.UserID)
	if len(keyBytes) > keyFieldWidth {
		keyBytes = keyBytes[:keyFieldWidth]
		for len(keyBytes) > 0 && !utf8.Valid(keyBytes) {
			keyBytes = keyBytes[:len(keyBytes)-1]
		}
	}
	padded := make([]byte, keyFieldWidth)
	copy(padded, keyBytes)
	for i := len(keyBytes); i < keyFieldWidth; i++ {
		padded[i] = ' '
	}
	line := append(append([]byte(nil), padded...), e.Value...)
	line = append(line, entryLineEnding(ending)...)
	return line, nil
}

func entryLineEnding(ending []byte) []byte {
	if len(ending) == 0 {
		return []byte{'\r', '\n'}
	}
	return ending
}

// ValidateRawValue ensures a three-digit moderation value.
func ValidateRawValue(value string) error {
	v := strings.TrimSpace(value)
	if !isThreeDigits(v) || strings.ContainsAny(v, "\r\n") {
		return ErrInvalidValue
	}
	return nil
}

// ValidateUserID rejects unsafe or oversized stored keys (no TrimSpace — callers must not pass untrimmed ids).
func ValidateUserID(id string) error {
	if id == "" {
		return ErrInvalidUserID
	}
	if strings.ContainsAny(id, "\r\n") {
		return ErrInvalidUserID
	}
	for _, r := range id {
		if unicode.IsSpace(r) {
			return ErrInvalidUserID
		}
	}
	if strings.ContainsAny(id, `/\.`) {
		return ErrInvalidUserID
	}
	if id == "." || id == ".." || strings.Contains(id, "..") {
		return ErrInvalidUserID
	}
	if len([]byte(id)) > keyFieldWidth {
		return ErrInvalidUserID
	}
	return nil
}

// ValueForState maps UI state to stored digits.
func ValueForState(state string) (string, error) {
	switch state {
	case "hide":
		return ValueHideAvatar, nil
	case "show":
		return ValueShowAvatar, nil
	default:
		return "", ErrInvalidValue
	}
}

// AccountUserIDFromFileName extracts the owning account id from a vrcset file name.
func AccountUserIDFromFileName(name string) (string, bool) {
	if !strings.HasSuffix(name, ShowHideFileSuffix) {
		return "", false
	}
	base := strings.TrimSuffix(name, ShowHideFileSuffix)
	if base == "" || strings.ContainsAny(base, `\/.`) {
		return "", false
	}
	return base, true
}
