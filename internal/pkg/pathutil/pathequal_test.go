package pathutil

import (
	"runtime"
	"testing"
)

func TestEqual_windowsCaseInsensitive(t *testing.T) {
	t.Parallel()
	a := `C:\Temp\CaseTest\Output_Log.txt`
	b := `c:\temp\casetest\output_log.txt`
	if !equal(a, b, "windows") {
		t.Fatalf("equal(%q, %q, windows) = false, want true", a, b)
	}
	if equal(a, b, "linux") {
		t.Fatalf("equal should be case-sensitive on linux")
	}
}

func TestEqual_usesRuntimeGOOS(t *testing.T) {
	t.Parallel()
	a := `C:\Temp\CaseTest\Output_Log.txt`
	b := `c:\temp\casetest\output_log.txt`
	if got, want := Equal(a, b), equal(a, b, runtime.GOOS); got != want {
		t.Fatalf("Equal(%q, %q) = %v, want %v (runtime.GOOS=%s)", a, b, got, want, runtime.GOOS)
	}
}
