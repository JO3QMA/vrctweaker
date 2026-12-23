package filesystem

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

var forbiddenOSWriteFuncs = map[string]bool{
	"WriteFile":  true,
	"CreateTemp": true,
	"Rename":     true,
	"OpenFile":   true,
	"Create":     true,
}

func checkNoDirectFileWrites(fset *token.FileSet, file *ast.File) []string {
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
					"%s:%d: dot import of os is forbidden in internal/infrastructure/filesystem",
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
	ast.Inspect(file, func(n ast.Node) bool {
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
		if forbiddenOSWriteFuncs[sel.Sel.Name] {
			pos := fset.Position(call.Pos())
			violations = append(violations, fmt.Sprintf(
				"%s:%d: direct %s.%s call is forbidden in internal/infrastructure/filesystem; use internal/platform/atomicfile.WriteWithBackup (or atomicfile.Write)",
				pos.Filename, pos.Line, ident.Name, sel.Sel.Name,
			))
		}
		return true
	})
	return violations
}

func TestFilesystemPackageUsesAtomicFileHelper(t *testing.T) {
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob *.go: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("expected Go files in internal/infrastructure/filesystem")
	}

	fset := token.NewFileSet()
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, name, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", name, parseErr)
		}
		for _, v := range checkNoDirectFileWrites(fset, file) {
			t.Error(v)
		}
	}
}

func TestCheckNoDirectFileWrites_rejectsViolations(t *testing.T) {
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
			name: "ad-hoc CreateTemp and Rename",
			src: `package p
import "os"
func f() {
	_, _ = os.CreateTemp(".", "*.tmp")
	_ = os.Rename("a", "b")
}`,
			wantCount: 2,
		},
		{
			name: "aliased os import",
			src: `package p
import osalias "os"
func f() { _, _ = osalias.OpenFile("a", osalias.O_CREATE, 0o644) }`,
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
			got := checkNoDirectFileWrites(fset, file)
			if len(got) != tc.wantCount {
				t.Fatalf("violations = %v (count %d), want %d", got, len(got), tc.wantCount)
			}
		})
	}
}
