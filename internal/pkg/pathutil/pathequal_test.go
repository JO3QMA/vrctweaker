package pathutil

import "testing"

func TestEqualGOOS_windowsCaseInsensitive(t *testing.T) {
	t.Parallel()
	a := `C:\Temp\CaseTest\Output_Log.txt`
	b := `c:\temp\casetest\output_log.txt`
	if !EqualGOOS(a, b, "windows") {
		t.Fatalf("EqualGOOS(%q, %q, windows) = false, want true", a, b)
	}
	if EqualGOOS(a, b, "linux") {
		t.Fatalf("EqualGOOS should be case-sensitive on linux")
	}
}
