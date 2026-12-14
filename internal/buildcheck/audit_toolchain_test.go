package buildcheck_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func readGoModVersion(t *testing.T, root string) string {
	t.Helper()
	f, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("open go.mod: %v", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			t.Errorf("close go.mod: %v", cerr)
		}
	}()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && fields[0] == "go" {
			return fields[1]
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan go.mod: %v", err)
	}
	t.Fatal("go directive not found in go.mod")
	return ""
}

func readMakefileTargetRecipe(t *testing.T, root, target string) []string {
	t.Helper()
	f, err := os.Open(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("open Makefile: %v", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			t.Errorf("close Makefile: %v", cerr)
		}
	}()

	prefix := target + ":"
	var recipe []string
	inTarget := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !inTarget {
			if strings.HasPrefix(line, prefix) {
				inTarget = true
			}
			continue
		}
		if strings.HasPrefix(line, "\t") {
			recipe = append(recipe, strings.TrimPrefix(line, "\t"))
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		break
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan Makefile: %v", err)
	}
	if !inTarget {
		t.Fatalf("target %q not found in Makefile", target)
	}
	return recipe
}

// TestAuditBackPinsGoToolchainToGoMod prevents `go run ...govulncheck@version`
// from ignoring the workspace go.mod and silently switching GOTOOLCHAIN to a
// newer Go patch release, which can hide stdlib CVEs in the pinned go.mod toolchain.
func TestAuditBackPinsGoToolchainToGoMod(t *testing.T) {
	root := repoRoot(t)
	goVersion := readGoModVersion(t, root)
	recipe := readMakefileTargetRecipe(t, root, "audit-back")

	foundGovulncheck := false
	for _, line := range recipe {
		if !strings.Contains(line, "govulncheck") {
			continue
		}
		foundGovulncheck = true
		if !strings.Contains(line, "GOTOOLCHAIN=") {
			t.Fatalf("Makefile audit-back invokes govulncheck without pinning GOTOOLCHAIN to go.mod (%s): %q", goVersion, line)
		}
	}
	if !foundGovulncheck {
		t.Fatal("Makefile audit-back target does not invoke govulncheck")
	}

	if _, err := exec.LookPath("make"); err != nil {
		return
	}
	cmd := exec.Command("make", "-n", "audit-back")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -n audit-back failed: %v\n%s", err, out)
	}
	want := "GOTOOLCHAIN=go" + goVersion
	if !strings.Contains(string(out), want) {
		t.Fatalf("make -n audit-back did not pin %q;\ngot:\n%s", want, out)
	}
}
