package usecase

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var forbiddenUsecaseOSWriteFuncs = map[string]bool{
	"WriteFile":  true,
	"CreateTemp": true,
	"OpenFile":   true,
	"Create":     true,
}

// allowedUsecaseDirectOSFileOps lists the narrow, justified low-level OS file
// operations in internal/usecase that cannot be expressed via atomicfile.Write.
// Key format: "<filename>:<funcName>".
var allowedUsecaseDirectOSFileOps = map[string]map[string]bool{
	// Atomically reserves an unused export filename via O_CREATE|O_EXCL before atomicfile.Write.
	"gallery_image_export.go:uniqueExportPath": {"OpenFile": true},
	// Streams a large HTTP release binary directly to a .part staging file.
	"ytdlp_release.go:downloadToFile": {"OpenFile": true},
	// Probes whether a Windows executable is locked (read/write open check, not a file write).
	"ytdlp_tools_link.go:tryOpenToolsPath": {"OpenFile": true},
	// Fallback restore from backup if os.Rename fails while swapping a symlinked executable.
	"ytdlp_tools_link.go:backupToolsEntry": {"WriteFile": true},
}

func checkUsecaseNoDirectFileWrites(fset *token.FileSet, file *ast.File, allowlist map[string]map[string]bool, usedAllowlist map[string]bool) []string {
	osAliases := map[string]bool{}
	for _, imp := range file.Imports {
		unquoted, err := strconv.Unquote(imp.Path.Value)
		if err != nil || unquoted != "os" {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "." {
				pos := fset.Position(imp.Pos())
				return []string{fmt.Sprintf(
					"%s:%d: dot import of os is forbidden in internal/usecase",
					pos.Filename, pos.Line,
				)}
			}
			if imp.Name.Name != "_" {
				osAliases[imp.Name.Name] = true
			}
		} else {
			osAliases["os"] = true
		}
	}
	if len(osAliases) == 0 {
		return nil
	}

	var violations []string
	checkNode := func(node ast.Node, funcName string) {
		ast.Inspect(node, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || !osAliases[ident.Name] {
				return true
			}
			if !forbiddenUsecaseOSWriteFuncs[sel.Sel.Name] {
				return true
			}
			pos := fset.Position(call.Pos())
			key := filepath.Base(pos.Filename) + ":" + funcName
			if allowlist != nil && allowlist[key][sel.Sel.Name] {
				if usedAllowlist != nil {
					usedAllowlist[key+":"+sel.Sel.Name] = true
				}
				return true
			}
			violations = append(violations, fmt.Sprintf(
				"%s:%d: direct %s.%s call is forbidden in internal/usecase (%s); use internal/platform/atomicfile.Write (or atomicfile.WriteWithBackup)",
				pos.Filename, pos.Line, ident.Name, sel.Sel.Name, funcName,
			))
			return true
		})
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body != nil {
				checkNode(d.Body, d.Name.Name)
			}
		default:
			checkNode(decl, "<package>")
		}
	}
	return violations
}

func TestUsecasePackageUsesAtomicFileHelper(t *testing.T) {
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob *.go: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("expected Go files in internal/usecase")
	}

	fset := token.NewFileSet()
	usedAllowlist := map[string]bool{}
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, name, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", name, parseErr)
		}
		for _, v := range checkUsecaseNoDirectFileWrites(fset, file, allowedUsecaseDirectOSFileOps, usedAllowlist) {
			t.Error(v)
		}
	}
	for loc, funcs := range allowedUsecaseDirectOSFileOps {
		for fn := range funcs {
			if !usedAllowlist[loc+":"+fn] {
				t.Errorf("stale allowlist entry %s (%s): remove from allowedUsecaseDirectOSFileOps", loc, fn)
			}
		}
	}
}

func TestCheckUsecaseNoDirectFileWrites_rejectsViolations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name: "direct os.WriteFile",
			src: `package p
import "os"
func f() { _ = os.WriteFile("a", nil, 0o644) }`,
			wantCount: 1,
		},
		{
			name: "ad-hoc CreateTemp atomic write",
			src: `package p
import "os"
func atomicWriteFile() {
	_, _ = os.CreateTemp(".", ".ytdlp-config-*.tmp")
}`,
			wantCount: 1,
		},
		{
			name: "direct os.Create and os.OpenFile",
			src: `package p
import "os"
func f() {
	_, _ = os.Create("a")
	_, _ = os.OpenFile("b", os.O_CREATE|os.O_WRONLY, 0o644)
}`,
			wantCount: 2,
		},
		{
			name: "aliased os import",
			src: `package p
import osalias "os"
func f() { _, _ = osalias.CreateTemp(".", "*.tmp") }`,
			wantCount: 1,
		},
		{
			name: "dot import of os",
			src: `package p
import . "os"
func f() { _ = WriteFile("a", nil, 0o644) }`,
			wantCount: 1,
		},
		{
			name: "read-only os calls and atomicfile allowed",
			src: `package p
import "os"
func f() {
	_, _ = os.ReadFile("a")
	_, _ = os.Stat("a")
	_ = os.Remove("a")
}`,
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "sample.go", tc.src, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := checkUsecaseNoDirectFileWrites(fset, file, nil, nil)
			if len(got) != tc.wantCount {
				t.Fatalf("violations = %v (count %d), want %d", got, len(got), tc.wantCount)
			}
		})
	}
}
