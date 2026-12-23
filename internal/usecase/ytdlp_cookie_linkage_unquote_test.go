package usecase

import "testing"

func TestUnquoteConfigArg_legacyQuotedPathWithBackslashN(t *testing.T) {
	// Legacy configs may quote paths without doubling backslashes: shlex keeps \n literal.
	const path = `C:\new\cookies.txt`
	got := unquoteConfigArg(`"` + path + `"`)
	if got != path {
		t.Fatalf("unquoteConfigArg = %q, want %q", got, path)
	}
}
