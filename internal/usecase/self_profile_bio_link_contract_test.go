package usecase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type selfProfileBioLinkContract struct {
	Cases []struct {
		Name   string `json:"name"`
		Raw    string `json:"raw"`
		WantOK bool   `json:"wantOk"`
		Want   string `json:"want"`
	} `json:"cases"`
}

func TestNormalizeSelfProfileBioLinks_sharedContract(t *testing.T) {
	t.Parallel()
	path := filepath.Join("..", "..", "contracts", "self_profile_bio_link.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read contract %s: %v", path, err)
	}
	var c selfProfileBioLinkContract
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("unmarshal contract: %v", err)
	}
	for _, tc := range c.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			got, normErr := normalizeSelfProfileBioLinks([]string{tc.Raw})
			if tc.WantOK {
				if normErr != nil {
					t.Fatalf("normalizeSelfProfileBioLinks(%q) unexpected error: %v", tc.Raw, normErr)
				}
				if len(got) != 1 || got[0] != tc.Want {
					t.Fatalf("got %v, want [%q]", got, tc.Want)
				}
				return
			}
			if normErr == nil {
				t.Fatalf("normalizeSelfProfileBioLinks(%q) expected error, got %v", tc.Raw, got)
			}
		})
	}
}

func TestNormalizeSelfProfileBioLinks_deduplicatesIDNAndLeadingZeroPorts(t *testing.T) {
	t.Parallel()
	got, err := normalizeSelfProfileBioLinks([]string{
		"https://例え.テスト/",
		"https://xn--r8jz45g.xn--zckzah/",
		"http://example.com:080/a",
		"http://example.com/a",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{
		"https://xn--r8jz45g.xn--zckzah/",
		"http://example.com/a",
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNormalizeSelfProfileBioLinks_deduplicatesIPAndDotSegmentPaths(t *testing.T) {
	t.Parallel()
	got, err := normalizeSelfProfileBioLinks([]string{
		"https://[0:0:0:0:0:0:0:1]/",
		"https://[::1]/",
		"http://127.1/",
		"http://127.0.0.1/",
		"https://example.com/a/../b",
		"https://example.com/b",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{
		"https://[::1]/",
		"http://127.0.0.1/",
		"https://example.com/b",
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("got %v, want %v", got, want)
	}
}
