package usecase

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// posixShlexSplit approximates Python shlex.split(s, comments=True) in POSIX mode (yt-dlp config parsing).
func posixShlexSplit(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	inQuote := byte(0)
	escaped := false
	trim := strings.TrimSpace(s)
	for i := 0; i < len(trim); i++ {
		c := trim[i]
		if escaped {
			cur.WriteByte(c)
			escaped = false
			continue
		}
		if inQuote != 0 {
			if c == '\\' && inQuote == '"' {
				if i+1 < len(trim) {
					switch trim[i+1] {
					case '"', '\\':
						cur.WriteByte(trim[i+1])
						i++
						continue
					}
				}
				cur.WriteByte(c)
				continue
			}
			if c == '\\' && inQuote == '\'' {
				escaped = true
				continue
			}
			if c == inQuote {
				inQuote = 0
				continue
			}
			cur.WriteByte(c)
			continue
		}
		if c == '#' {
			break
		}
		if c == '"' || c == '\'' {
			inQuote = c
			continue
		}
		if unicode.IsSpace(rune(c)) {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out, nil
}

func TestQuoteConfigArg_ytdlpPosixShlexRoundTrip(t *testing.T) {
	paths := []string{
		`C:\Users\foo\cookies.txt`,
		`C:\Users\foo\my cookies.txt`,
		`C:\Users\foo\hash#name.txt`,
		`C:\Users\foo\quote"file.txt`,
		`D:\path\with'apostrophe.txt`,
		`C:\Users\foo\$pecial.txt`,
		`C:\Users\foo\back` + "`tick.txt",
		`C:\new\cookies.txt`,
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			line := "--cookies " + quoteConfigArg(path)
			parts, err := posixShlexSplit(line)
			if err != nil {
				t.Fatal(err)
			}
			if len(parts) != 2 || parts[0] != "--cookies" || parts[1] != path {
				t.Fatalf("posix shlex split %q => %v, want [--cookies %q]", line, parts, path)
			}
			_, rest, ok := splitConfigOption(strings.TrimSpace(line))
			if !ok || rest != path {
				t.Fatalf("splitConfigOption rest = %q, want %q", rest, path)
			}
		})
	}
}

func TestSetCookiesFileSource_configLineRoundTripsViaGetStatus(t *testing.T) {
	uc, _, dir := newCookieUC(t)
	cookies := filepath.Join(dir, "hash#cookies.txt")
	if err := os.WriteFile(cookies, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ackCookie(t, uc)
	if err := uc.SetCookiesFileSource(context.Background(), cookies); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "config")
	got, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(strings.Split(string(got), "\n")[0])
	parts, err := posixShlexSplit(line)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[1] != cookies {
		t.Fatalf("shlex %q => %v want path %q", line, parts, cookies)
	}
	st, err := uc.GetStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.CookiesFilePath != cookies {
		t.Fatalf("status path %q want %q", st.CookiesFilePath, cookies)
	}
}
