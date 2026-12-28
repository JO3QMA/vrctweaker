package wailsapp

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/media"
	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/infrastructure/filesystem"
	"vrchat-tweaker/internal/infrastructure/sqlite"
	"vrchat-tweaker/internal/usecase"
)

func TestScreenshotPathInGalleryScope_emptyPrefixFailsClosed(t *testing.T) {
	err := screenshotPathInGalleryScope("/Pictures/VRChat/a.png", "")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unresolved") {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestScreenshotPathInGalleryScope_requiresPrefix(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	err := screenshotPathInGalleryScope(`/Pictures/VRChat/2024/a.png`, prefix)
	if err != nil {
		t.Fatal(err)
	}
	err = screenshotPathInGalleryScope(`/Other/a.png`, prefix)
	if err == nil {
		t.Fatal("expected out of scope")
	}
}

func TestPathHasScopePrefix_caseSensitivity(t *testing.T) {
	prefix := `C:/Users/Alice/Pictures/VRChat/`
	mixedCase := `c:/users/alice/pictures/vrchat/2026/shot.png`
	sibling := `c:/users/alice/pictures/vrchat_old/shot.png`

	if !media.PathHasGalleryScopePrefix(mixedCase, prefix, true) {
		t.Fatalf("expected case-insensitive match for %q under %q", mixedCase, prefix)
	}
	if media.PathHasGalleryScopePrefix(sibling, prefix, true) {
		t.Fatalf("expected sibling folder %q to be rejected under %q", sibling, prefix)
	}
	if media.PathHasGalleryScopePrefix(mixedCase, prefix, false) {
		t.Fatalf("expected case-sensitive mismatch for %q under %q", mixedCase, prefix)
	}
}

func TestValidateExportedRevealPath_acceptsScopedExportPath(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := filepath.Join(`/Pictures/VRChat/2024`, usecase.GalleryExportSubdir, `shot_export.jpg`)
	if err := validateExportedRevealPath(path, prefix); err != nil {
		t.Fatal(err)
	}
}

func TestValidateExportedRevealPath_rejectsOutsideGalleryScope(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := filepath.Join(`/Other`, usecase.GalleryExportSubdir, `shot_export.jpg`)
	if err := validateExportedRevealPath(path, prefix); err == nil {
		t.Fatal("expected out of gallery scope")
	}
}

func TestValidateExportedRevealPath_rejectsOutsideExportSubdir(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	path := `/Pictures/VRChat/2024/shot_export.jpg`
	if err := validateExportedRevealPath(path, prefix); err == nil {
		t.Fatal("expected path outside export subdir")
	}
}

func TestValidateExportedRevealPath_rejectsDotDotOutsideGalleryAfterClean(t *testing.T) {
	prefix := `/Pictures/VRChat/`
	raw := filepath.Join(`/Pictures/VRChat/x/..`, `..`, `..`, `tmp`, usecase.GalleryExportSubdir, `a.jpg`)
	if err := validateExportedRevealPath(raw, prefix); err == nil {
		t.Fatal("expected rejection when clean path escapes gallery scope")
	}
}

func TestGalleryDesktopCallsRequireScopedPath(t *testing.T) {
	const desktopImportPath = "vrchat-tweaker/internal/infrastructure/desktop"
	const allowedFile = "app_gallery_scope.go"

	matches, err := filepath.Glob("app_gallery*.go")
	if err != nil {
		t.Fatalf("glob app_gallery*.go: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("expected app_gallery*.go files")
	}

	fset := token.NewFileSet()
	foundOpenHelper := false
	foundRevealHelper := false

	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, name, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", name, parseErr)
		}

		desktopAliases := map[string]bool{}
		for _, imp := range file.Imports {
			unquoted, uErr := strconv.Unquote(imp.Path.Value)
			if uErr != nil || unquoted != desktopImportPath {
				continue
			}
			if imp.Name != nil {
				desktopAliases[imp.Name.Name] = true
			} else {
				desktopAliases["desktop"] = true
			}
		}

		if name != allowedFile && len(desktopAliases) > 0 {
			t.Errorf(
				"%s imports %s directly; route gallery open/reveal calls through resolveScopedScreenshotPath / resolveScopedExportRevealPath and openScopedGalleryFile / revealScopedGalleryFile in %s",
				name, desktopImportPath, allowedFile,
			)
		}

		if name == allowedFile {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv != nil {
					continue
				}
				if fn.Name.Name != "openScopedGalleryFile" && fn.Name.Name != "revealScopedGalleryFile" {
					continue
				}
				if fn.Name.Name == "openScopedGalleryFile" {
					foundOpenHelper = true
				} else {
					foundRevealHelper = true
				}
				if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
					t.Errorf("%s must accept a single scopedGalleryPath parameter", fn.Name.Name)
					continue
				}
				paramIdent, ok := fn.Type.Params.List[0].Type.(*ast.Ident)
				if !ok || paramIdent.Name != "scopedGalleryPath" {
					t.Errorf("%s parameter must be scopedGalleryPath, got %T", fn.Name.Name, fn.Type.Params.List[0].Type)
				}
			}
		}
	}

	if !foundOpenHelper || !foundRevealHelper {
		t.Fatalf("expected openScopedGalleryFile and revealScopedGalleryFile in %s (found open=%v reveal=%v)", allowedFile, foundOpenHelper, foundRevealHelper)
	}
}

func newTestGalleryScopeApp(t *testing.T) (*App, string, *sqlite.ScreenshotRepository) {
	t.Helper()
	db, err := sqlite.Open(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	galleryRoot := filepath.Join(t.TempDir(), "Pictures", "VRChat")
	if err := os.MkdirAll(galleryRoot, 0o755); err != nil {
		t.Fatalf("mkdir galleryRoot: %v", err)
	}

	cfgRepo := filesystem.NewVRChatConfigFileRepository(filepath.Join(t.TempDir(), "config.json"))
	if err := cfgRepo.Write(&vrchatconfig.VRChatConfig{PictureOutputFolder: galleryRoot}); err != nil {
		t.Fatalf("write config: %v", err)
	}

	mediaRepo := sqlite.NewScreenshotRepository(db)
	a := NewApp()
	a.media = usecase.NewMediaUseCase(mediaRepo, nil, nil)
	a.vrchatConfigRepo = cfgRepo
	a.setInitReadyForTest(context.Background())
	return a, galleryRoot, mediaRepo
}

func TestOpenScreenshotExternally_enforcesGalleryScopeAndRegularFile(t *testing.T) {
	a, galleryRoot, repo := newTestGalleryScopeApp(t)

	var opened []string
	origOpen := galleryDesktopOpen
	galleryDesktopOpen = func(p string) error {
		opened = append(opened, p)
		return nil
	}
	t.Cleanup(func() { galleryDesktopOpen = origOpen })

	outsideFile := filepath.Join(t.TempDir(), "outside.png")
	if err := os.WriteFile(outsideFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "out", FilePath: outsideFile}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("out"); err == nil {
		t.Fatal("expected out-of-scope screenshot to be rejected")
	}
	if len(opened) != 0 {
		t.Fatalf("desktop open must not be called on out-of-scope path, got %v", opened)
	}

	traversalPath := filepath.Join(galleryRoot, "sub", "..", "..", "outside.png")
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "trav", FilePath: traversalPath}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("trav"); err == nil {
		t.Fatal("expected .. traversal escaping gallery root to be rejected")
	}

	dirInScope := filepath.Join(galleryRoot, "subdir")
	if err := os.MkdirAll(dirInScope, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "dir", FilePath: dirInScope}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("dir"); err == nil {
		t.Fatal("expected directory path to be rejected")
	}

	symlinkFile := filepath.Join(galleryRoot, "escape-link.png")
	if err := os.Symlink(outsideFile, symlinkFile); err != nil {
		t.Fatalf("symlink file: %v", err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "sym-file", FilePath: symlinkFile}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("sym-file"); err == nil {
		t.Fatal("expected file symlink escaping gallery root to be rejected")
	}

	outsideDir := filepath.Dir(outsideFile)
	symlinkDir := filepath.Join(galleryRoot, "escape-dir")
	if err := os.Symlink(outsideDir, symlinkDir); err != nil {
		t.Fatalf("symlink dir: %v", err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "sym-dir", FilePath: filepath.Join(symlinkDir, "outside.png")}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("sym-dir"); err == nil {
		t.Fatal("expected path through symlinked directory escaping gallery root to be rejected")
	}
	if len(opened) != 0 {
		t.Fatalf("desktop open must not be called for invalid/symlink paths, got %v", opened)
	}

	validDir := filepath.Join(galleryRoot, "2026-12")
	if err := os.MkdirAll(validDir, 0o755); err != nil {
		t.Fatal(err)
	}
	validFile := filepath.Join(validDir, "shot.png")
	if err := os.WriteFile(validFile, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantRealFile, err := filepath.EvalSymlinks(validFile)
	if err != nil {
		t.Fatal(err)
	}
	dirtyValid := filepath.Join(validDir, ".", "shot.png")
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "ok", FilePath: dirtyValid}); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenScreenshotExternally("ok"); err != nil {
		t.Fatalf("expected valid in-scope screenshot to open: %v", err)
	}
	if len(opened) != 1 || opened[0] != wantRealFile {
		t.Fatalf("expected resolved path %q, got %v", wantRealFile, opened)
	}
}

func TestRevealScreenshotInFileManager_enforcesGalleryScope(t *testing.T) {
	a, galleryRoot, repo := newTestGalleryScopeApp(t)

	var revealed []string
	origReveal := galleryDesktopReveal
	galleryDesktopReveal = func(p string) error {
		revealed = append(revealed, p)
		return nil
	}
	t.Cleanup(func() { galleryDesktopReveal = origReveal })

	outsideFile := filepath.Join(t.TempDir(), "secret.png")
	if err := os.WriteFile(outsideFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "out", FilePath: outsideFile}); err != nil {
		t.Fatal(err)
	}
	if err := a.RevealScreenshotInFileManager("out"); err == nil {
		t.Fatal("expected out-of-scope screenshot to be rejected")
	}
	if len(revealed) != 0 {
		t.Fatalf("desktop reveal must not be called on out-of-scope path, got %v", revealed)
	}

	validFile := filepath.Join(galleryRoot, "shot.png")
	if err := os.WriteFile(validFile, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantRealFile, err := filepath.EvalSymlinks(validFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), &media.Screenshot{ID: "ok", FilePath: validFile}); err != nil {
		t.Fatal(err)
	}
	if err := a.RevealScreenshotInFileManager("ok"); err != nil {
		t.Fatalf("expected valid in-scope screenshot to reveal: %v", err)
	}
	if len(revealed) != 1 || revealed[0] != wantRealFile {
		t.Fatalf("expected %q, got %v", wantRealFile, revealed)
	}
}

func TestRevealExportedFile_enforcesExportSubdirAndGalleryScope(t *testing.T) {
	a, galleryRoot, _ := newTestGalleryScopeApp(t)

	var revealed []string
	origReveal := galleryDesktopReveal
	galleryDesktopReveal = func(p string) error {
		revealed = append(revealed, p)
		return nil
	}
	t.Cleanup(func() { galleryDesktopReveal = origReveal })

	if err := a.RevealExportedFile(""); err == nil {
		t.Fatal("expected empty path error")
	}
	if err := a.RevealExportedFile(filepath.Join(galleryRoot, "shot_export.jpg")); err == nil {
		t.Fatal("expected rejection outside export subdir")
	}
	traversal := filepath.Join(galleryRoot, "x", "..", "..", "outside", usecase.GalleryExportSubdir, "a.jpg")
	if err := a.RevealExportedFile(traversal); err == nil {
		t.Fatal("expected rejection on .. traversal escaping gallery root")
	}

	exportDir := filepath.Join(galleryRoot, "2026-12", usecase.GalleryExportSubdir)
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		t.Fatal(err)
	}
	missingExport := filepath.Join(exportDir, "does-not-exist.jpg")
	if err := a.RevealExportedFile(missingExport); err == nil {
		t.Fatal("expected rejection when exported file does not exist")
	}

	outsideFile := filepath.Join(t.TempDir(), "secret.jpg")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlinkExport := filepath.Join(exportDir, "escape.jpg")
	if err := os.Symlink(outsideFile, symlinkExport); err != nil {
		t.Fatalf("symlink export file: %v", err)
	}
	if err := a.RevealExportedFile(symlinkExport); err == nil {
		t.Fatal("expected rejection when exported file symlink points outside gallery scope")
	}

	outsideExportDir := filepath.Join(t.TempDir(), usecase.GalleryExportSubdir)
	if err := os.MkdirAll(outsideExportDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outsideExportFile := filepath.Join(outsideExportDir, "escaped.jpg")
	if err := os.WriteFile(outsideExportFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlinkExportParent := filepath.Join(galleryRoot, "sym-month")
	if err := os.MkdirAll(symlinkExportParent, 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkExportDir := filepath.Join(symlinkExportParent, usecase.GalleryExportSubdir)
	if err := os.Symlink(outsideExportDir, symlinkExportDir); err != nil {
		t.Fatalf("symlink export dir: %v", err)
	}
	if err := a.RevealExportedFile(filepath.Join(symlinkExportDir, "escaped.jpg")); err == nil {
		t.Fatal("expected rejection when export subdir symlink escapes gallery scope")
	}
	if len(revealed) != 0 {
		t.Fatalf("desktop reveal must not be called for invalid export paths, got %v", revealed)
	}

	validExport := filepath.Join(exportDir, "shot_export.jpg")
	if err := os.WriteFile(validExport, []byte("jpg"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantRealExport, err := filepath.EvalSymlinks(validExport)
	if err != nil {
		t.Fatal(err)
	}
	dirtyExport := filepath.Join(galleryRoot, "2026-12", ".", usecase.GalleryExportSubdir, "shot_export.jpg")
	if err := a.RevealExportedFile(dirtyExport); err != nil {
		t.Fatalf("expected valid export path to succeed: %v", err)
	}
	if len(revealed) != 1 || revealed[0] != wantRealExport {
		t.Fatalf("expected resolved path %q, got %v", wantRealExport, revealed)
	}
}
