package usecase

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"vrchat-tweaker/internal/domain/vrchatconfig"
)

func TestWindowsVolumeName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{`C:\Users\me\AppData\LocalLow\Unity\Temp`, "C:"},
		{`d:\VRChat\Cache`, "D:"},
		{`E:/cache`, "E:"},
		{`\\server\share\cache`, `\\server\share`},
		{`\\?\C:\VRChat\Cache`, "C:"},
		{`\\.\D:\VRChat\Cache`, "D:"},
		{`\\?\UNC\server\share\cache`, `\\server\share`},
		{"", ""},
		{"relative", ""},
	}
	for _, tc := range cases {
		if got := windowsVolumeName(tc.in); got != tc.want {
			t.Errorf("windowsVolumeName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUnityTempCandidatePath(t *testing.T) {
	t.Parallel()
	got, err := unityTempCandidatePath(`D:\VRChat\Cache`)
	if err != nil {
		t.Fatal(err)
	}
	want := `D:\VRChatTweaker\UnityTemp`
	if got != want {
		t.Fatalf("candidate = %q, want %q", got, want)
	}
	if _, emptyErr := unityTempCandidatePath(""); emptyErr == nil {
		t.Fatal("empty cache dir should fail")
	}
	if _, newlineErr := unityTempCandidatePath("D:\\VRChat\nCache"); newlineErr == nil {
		t.Fatal("newline in cache dir should fail")
	}
	if _, uncErr := unityTempCandidatePath(`\\server\share\cache`); uncErr == nil {
		t.Fatal("UNC cache dir should fail")
	}
	got, err = unityTempCandidatePath(`\\?\E:\VRChat\Cache`)
	if err != nil {
		t.Fatal(err)
	}
	if got != `E:\VRChatTweaker\UnityTemp` {
		t.Fatalf("extended candidate = %q", got)
	}
}

func TestNormalizeJunctionTarget_unc(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{`\??\C:\VRChatTweaker\UnityTemp`, `C:\VRChatTweaker\UnityTemp`},
		{`\\?\D:\VRChatTweaker\UnityTemp`, `D:\VRChatTweaker\UnityTemp`},
		{`\??\UNC\server\share\UnityTemp`, `\\server\share\UnityTemp`},
		{`\\?\UNC\server\share\UnityTemp`, `\\server\share\UnityTemp`},
		{`\??\unc\Server\Share\UnityTemp`, `\\Server\Share\UnityTemp`},
	}
	for _, tc := range cases {
		if got := normalizeJunctionTarget(tc.in); got != tc.want {
			t.Errorf("normalizeJunctionTarget(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUnityTempSameDrive_extendedPrefix(t *testing.T) {
	t.Parallel()
	if !unityTempSameDrive(`C:\Users\x\AppData\LocalLow\Unity\Temp`, `\\?\C:\VRChat\Cache`) {
		t.Fatal(`\\?\C: should match C:`)
	}
}

func TestUnityTempSameDrive(t *testing.T) {
	t.Parallel()
	if !unityTempSameDrive(`C:\Users\x\AppData\LocalLow\Unity\Temp`, `C:\VRChat\Cache`) {
		t.Fatal("C: vs C: should be same drive")
	}
	if unityTempSameDrive(`C:\Users\x\AppData\LocalLow\Unity\Temp`, `D:\VRChat\Cache`) {
		t.Fatal("C: vs D: should be different drives")
	}
}

func TestRejectUnityTempPath_traversalAndNewlines(t *testing.T) {
	t.Parallel()
	if err := rejectUnityTempPath("D:\\VRChatTweaker\\UnityTemp"); err != nil {
		t.Fatalf("clean path: %v", err)
	}
	if err := rejectUnityTempPath("D:\\VRChatTweaker\\..\\Windows"); err == nil {
		t.Fatal(".. segment should be rejected")
	}
	if err := rejectUnityTempPath("D:\\foo\nbar"); err == nil {
		t.Fatal("newline should be rejected")
	}
	if err := rejectUnityTempPath("D:\\foo\rbar"); err == nil {
		t.Fatal("CR should be rejected")
	}
	if err := rejectUnityTempPath(""); err == nil {
		t.Fatal("empty should be rejected")
	}
}

func TestClassifyUnityTempReparse(t *testing.T) {
	t.Parallel()
	kind, target := classifyUnityTempInspect(unityTempInspect{
		exists:      true,
		isDir:       true,
		isReparse:   true,
		reparseTag:  ioReparseTagMountPoint,
		target:      `D:\VRChatTweaker\UnityTemp`,
		targetExist: true,
	})
	if kind != UnityTempKindJunction || target != `D:\VRChatTweaker\UnityTemp` {
		t.Fatalf("junction: kind=%q target=%q", kind, target)
	}

	kind, target = classifyUnityTempInspect(unityTempInspect{
		exists:      true,
		isDir:       true,
		isReparse:   true,
		reparseTag:  ioReparseTagMountPoint,
		target:      `D:\missing`,
		targetExist: false,
	})
	if kind != UnityTempKindBroken || target != `D:\missing` {
		t.Fatalf("broken: kind=%q target=%q", kind, target)
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{exists: false})
	if kind != UnityTempKindNormal {
		t.Fatalf("missing = %q, want normal", kind)
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{exists: true, isDir: true})
	if kind != UnityTempKindNormal {
		t.Fatalf("plain dir = %q, want normal", kind)
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{
		exists:     true,
		isDir:      true,
		isReparse:  true,
		reparseTag: 0xA000000C, // IO_REPARSE_TAG_SYMLINK
		target:     `D:\elsewhere`,
	})
	if kind != UnityTempKindOther {
		t.Fatalf("non-junction reparse = %q, want other", kind)
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{
		exists:    true,
		isDir:     true,
		isReparse: true,
	})
	if kind != UnityTempKindOther {
		t.Fatalf("unreadable reparse = %q, want other", kind)
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{exists: true, isDir: false})
	if kind != UnityTempKindOther {
		t.Fatalf("plain file = %q, want other", kind)
	}

	if !isUnityTempVolumeMountTarget(`\??\Volume{1234}\`) {
		t.Fatal("volume mount substitute should be detected")
	}
	if isUnityTempVolumeMountTarget(`\??\D:\VRChatTweaker\UnityTemp`) {
		t.Fatal("directory junction should not look like a volume mount")
	}

	kind, _ = classifyUnityTempInspect(unityTempInspect{
		exists:      true,
		isDir:       true,
		isReparse:   true,
		reparseTag:  ioReparseTagMountPoint,
		target:      `Volume{1234}\`,
		targetExist: false,
	})
	if kind != UnityTempKindOther {
		t.Fatalf("volume mount = %q, want other", kind)
	}
}

func TestGetUnityTempJunctionStatus_unsupportedOnNonWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows reports a real LocalLow path")
	}
	uc := newTestUnityTempUC(t, "", stubVRChatRunning{}, "")
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Supported {
		t.Fatal("expected unsupported on non-Windows")
	}
	if st.Kind != UnityTempKindUnsupported {
		t.Fatalf("kind = %q", st.Kind)
	}
	if st.Available {
		t.Fatal("available should be false")
	}
	if st.UnavailableReason != UnityTempUnavailableUnsupported {
		t.Fatalf("reason = %q", st.UnavailableReason)
	}
}

func TestCreateUnityTempJunction_unsupportedOnNonWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows is supported")
	}
	uc := newTestUnityTempUC(t, t.TempDir(), stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Create(); !errors.Is(err, ErrUnityTempUnsupported) {
		t.Fatalf("err = %v, want ErrUnityTempUnsupported", err)
	}
}

func TestRemoveUnityTempJunction_unsupportedOnNonWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows is supported")
	}
	uc := newTestUnityTempUC(t, t.TempDir(), stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Remove(); !errors.Is(err, ErrUnityTempUnsupported) {
		t.Fatalf("err = %v, want ErrUnityTempUnsupported", err)
	}
}

func TestUnityTempJunction_statusAndGuards(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}

	t.Run("normalAvailable", func(t *testing.T) {
		uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
		st, err := uc.Status()
		if err != nil {
			t.Fatal(err)
		}
		if !st.Supported || st.Kind != UnityTempKindNormal {
			t.Fatalf("status = %+v", st)
		}
		if st.TempPath != tempPath {
			t.Fatalf("tempPath = %q", st.TempPath)
		}
		if !st.Available {
			t.Fatalf("expected available, reason=%q", st.UnavailableReason)
		}
		if st.CandidatePath == "" {
			t.Fatal("candidate path empty")
		}
	})

	t.Run("cacheUnset", func(t *testing.T) {
		uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, "")
		st, err := uc.Status()
		if err != nil {
			t.Fatal(err)
		}
		if st.Available || st.UnavailableReason != UnityTempUnavailableCacheUnset {
			t.Fatalf("status = %+v", st)
		}
		if err := uc.Create(); !errors.Is(err, ErrUnityTempCacheUnset) {
			t.Fatalf("Create err = %v", err)
		}
	})

	t.Run("sameDrive", func(t *testing.T) {
		uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `C:\VRChat\Cache`)
		uc.volumeOf = func(string) string { return "C:" }
		st, err := uc.Status()
		if err != nil {
			t.Fatal(err)
		}
		if st.Available || st.UnavailableReason != UnityTempUnavailableSameDrive {
			t.Fatalf("status = %+v", st)
		}
		if err := uc.Create(); !errors.Is(err, ErrUnityTempSameDrive) {
			t.Fatalf("Create err = %v", err)
		}
	})

	t.Run("vrchatRunningBlocksCreateAndRemove", func(t *testing.T) {
		uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{running: true}, `D:\VRChat\Cache`)
		if err := uc.Create(); !errors.Is(err, ErrUnityTempVRChatRunning) {
			t.Fatalf("Create err = %v", err)
		}
		if err := uc.Remove(); !errors.Is(err, ErrUnityTempVRChatRunning) {
			t.Fatalf("Remove err = %v", err)
		}
	})
}

func TestCreateUnityTempJunction_movesNormalFolderAndDoesNotFollow(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(tempPath, "download.tmp")
	if err := os.WriteFile(keep, []byte("tmp"), 0o644); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindJunction {
		t.Fatalf("kind = %q, want junction", st.Kind)
	}
	if _, err := os.Stat(keep); !os.IsNotExist(err) {
		t.Fatal("existing temp files should be deleted")
	}
	if _, err := os.Stat(st.CandidatePath); err != nil {
		t.Fatalf("candidate dir: %v", err)
	}
}

func TestCreateUnityTempJunction_relinkDoesNotDeleteOldTarget(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	oldTarget := filepath.Join(t.TempDir(), "old-target")
	if err := os.MkdirAll(oldTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(oldTarget, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setJunction(tempPath, oldTarget)

	if err := uc.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("old junction target must remain: %v", err)
	}
}

func TestCreateUnityTempJunction_restoresFolderOnFailure(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(tempPath, "keep.tmp")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.createErr = errors.New("boom")

	if err := uc.Create(); !errors.Is(err, ErrUnityTempFailed) {
		t.Fatalf("err = %v, want ErrUnityTempFailed", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("original temp folder must be restored: %v", err)
	}
}

func TestRemoveUnityTempJunction_doesNotDeleteTargetContents(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	target := filepath.Join(t.TempDir(), "UnityTemp")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setJunction(tempPath, target)

	if err := uc.Remove(); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("junction target contents must remain: %v", err)
	}
	info, err := os.Lstat(tempPath)
	if err != nil {
		t.Fatalf("temp dir should be restored: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("restored temp is not a directory")
	}
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindNormal {
		t.Fatalf("kind = %q, want normal", st.Kind)
	}
}

func TestRemoveUnityTempJunction_brokenJunction(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setJunction(tempPath, filepath.Join(t.TempDir(), "missing-target"))

	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindBroken {
		t.Fatalf("kind = %q, want broken", st.Kind)
	}
	if err := uc.Remove(); err != nil {
		t.Fatalf("Remove broken: %v", err)
	}
}

func TestCreateUnityTempJunction_replacesLeftoverPlainBackup(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	bak := tempPath + ".vrctweaker-bak"
	if err := os.MkdirAll(bak, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bak, "old.tmp"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindJunction {
		t.Fatalf("kind = %q, want junction", st.Kind)
	}
	if _, err := os.Stat(bak); !os.IsNotExist(err) {
		t.Fatal("leftover plain backup should be removed")
	}
}

func TestCreateUnityTempJunction_refusesBackupJunction(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	stay := filepath.Join(tempPath, "stay.tmp")
	if err := os.WriteFile(stay, []byte("stay"), 0o644); err != nil {
		t.Fatal(err)
	}
	keepTarget := filepath.Join(t.TempDir(), "bak-target")
	if err := os.MkdirAll(keepTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(keepTarget, "keep.bin")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	bak := tempPath + ".vrctweaker-bak"

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setJunction(bak, keepTarget)

	if err := uc.Create(); !errors.Is(err, ErrUnityTempFailed) {
		t.Fatalf("err = %v, want ErrUnityTempFailed", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("backup junction target must remain: %v", err)
	}
	if _, err := os.Stat(stay); err != nil {
		t.Fatalf("temp folder should stay in place: %v", err)
	}
}

func TestCreateUnityTempJunction_keepsBackupWhenTempMissing(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	bak := tempPath + ".vrctweaker-bak"
	if err := os.MkdirAll(bak, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(bak, "original.tmp")
	if err := os.WriteFile(keep, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("backup that may be the only original must remain: %v", err)
	}
}

func TestCreateUnityTempJunction_refusesNonJunctionReparse(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setForeignReparse(tempPath, 0xA000000C, `D:\elsewhere`)

	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindOther {
		t.Fatalf("kind = %q, want other", st.Kind)
	}
	if st.Available {
		t.Fatal("foreign reparse should not be available")
	}
	if err := uc.Create(); !errors.Is(err, ErrUnityTempNotJunction) {
		t.Fatalf("Create err = %v, want ErrUnityTempNotJunction", err)
	}
	if _, ok := fake.junctions[filepath.Clean(tempPath)]; ok {
		t.Fatal("foreign reparse must not be replaced")
	}
	if len(fake.createdTargets) != 0 {
		t.Fatalf("createJunction calls = %v", fake.createdTargets)
	}
}

func TestRemoveUnityTempJunction_refusesNonJunctionReparse(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setForeignReparse(tempPath, 0xA000000C, `D:\elsewhere`)

	if err := uc.Remove(); !errors.Is(err, ErrUnityTempNotJunction) {
		t.Fatalf("Remove err = %v, want ErrUnityTempNotJunction", err)
	}
	if fake.foreign[filepath.Clean(tempPath)].tag != 0xA000000C {
		t.Fatal("foreign reparse must remain")
	}
}

func TestCreateUnityTempJunction_doesNotRestoreEmptyTarget(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	fake.setJunction(tempPath, "")
	fake.createErr = errors.New("create failed")

	if err := uc.Create(); !errors.Is(err, ErrUnityTempRestoreFailed) && !errors.Is(err, ErrUnityTempFailed) {
		t.Fatalf("Create err = %v", err)
	}
	for _, target := range fake.createdTargets {
		if strings.TrimSpace(target) == "" {
			t.Fatalf("createJunction restored empty target: %v", fake.createdTargets)
		}
	}
}

func TestStatusUnityTempJunction_keepsJunctionWhenCacheConfigInvalid(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	fake := uc.ops.(*fakeUnityTempOps)
	target := filepath.Join(t.TempDir(), "UnityTemp")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	fake.setJunction(tempPath, target)
	uc.readConfig = func() (*vrchatconfig.VRChatConfig, error) {
		return nil, errors.New("config json broken")
	}

	st, err := uc.Status()
	if err != nil {
		t.Fatalf("Status should keep junction state: %v", err)
	}
	if st.Kind != UnityTempKindJunction {
		t.Fatalf("kind = %q, want junction", st.Kind)
	}
	if st.Available {
		t.Fatal("invalid cache config should not be available")
	}
	if st.UnavailableReason != UnityTempUnavailableCacheUnreadable {
		t.Fatalf("reason = %q, want cache_unreadable", st.UnavailableReason)
	}
	if err := uc.Remove(); err != nil {
		t.Fatalf("Remove should still work: %v", err)
	}
}

func TestStatusUnityTempJunction_unsafeCacheIsNotUnset(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `\\server\share\cache`)
	uc.candidatePath = unityTempCandidatePath
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Available {
		t.Fatal("UNC cache should not be available")
	}
	if st.UnavailableReason != UnityTempUnavailableUnsafeCache {
		t.Fatalf("reason = %q, want unsafe_cache", st.UnavailableReason)
	}
}

func TestRemoveUnityTempJunction_refusesPlainFile(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tempPath, []byte("not-a-dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	st, err := uc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != UnityTempKindOther {
		t.Fatalf("kind = %q, want other", st.Kind)
	}
	if err := uc.Remove(); !errors.Is(err, ErrUnityTempNotJunction) {
		t.Fatalf("Remove err = %v, want ErrUnityTempNotJunction", err)
	}
}

func TestRemoveUnityTempJunction_refusesNormalFolder(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, `D:\VRChat\Cache`)
	if err := uc.Remove(); !errors.Is(err, ErrUnityTempNotJunction) {
		t.Fatalf("err = %v, want ErrUnityTempNotJunction", err)
	}
}

func TestCreateUnityTempJunction_rechecksRunningBeforeMutate(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	checks := 0
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunningFn(func() (bool, error) {
		checks++
		return checks >= 2, nil
	}), `D:\VRChat\Cache`)
	if err := uc.Create(); !errors.Is(err, ErrUnityTempVRChatRunning) {
		t.Fatalf("err = %v, want running", err)
	}
	if checks < 2 {
		t.Fatalf("VRChatRunning checks = %d, want >= 2", checks)
	}
}

func TestCreateUnityTempJunction_rejectsUnsafeCandidate(t *testing.T) {
	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, "Unity", "Temp")
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		t.Fatal(err)
	}
	uc := newFakeUnityTempUC(t, tempPath, stubVRChatRunning{}, "D:\\VRChat\nCache")
	if err := uc.Create(); err == nil {
		t.Fatal("expected error for newline cache path")
	}
}

func newTestUnityTempUC(t *testing.T, tempPath string, running VRChatRunningChecker, cacheDir string) *UnityTempJunctionUseCase {
	t.Helper()
	uc := NewUnityTempJunctionUseCase(
		func() (*vrchatconfig.VRChatConfig, error) {
			return &vrchatconfig.VRChatConfig{CacheDirectory: cacheDir}, nil
		},
		running,
		func() (string, error) {
			if tempPath == "" {
				return "", errors.New("no temp path")
			}
			return tempPath, nil
		},
	)
	return uc
}

func newFakeUnityTempUC(t *testing.T, tempPath string, running VRChatRunningChecker, cacheDir string) *UnityTempJunctionUseCase {
	t.Helper()
	uc := newTestUnityTempUC(t, tempPath, running, cacheDir)
	uc.ops = newFakeUnityTempOps()
	uc.supported = true
	uc.volumeOf = func(p string) string {
		if v := windowsVolumeName(p); v != "" {
			return v
		}
		// Fake Linux temp paths live on a synthetic C: so D: cache is a different drive.
		if strings.HasPrefix(p, tempPath) || strings.HasPrefix(tempPath, p) {
			return "C:"
		}
		return "C:"
	}
	uc.candidatePath = func(cache string) (string, error) {
		if err := rejectUnityTempPath(cache); err != nil {
			return "", err
		}
		vol := windowsVolumeName(cache)
		if vol == "" {
			return "", ErrUnityTempFailed
		}
		// Keep the candidate inside the test temp tree while preserving the drive letter in volume checks.
		return filepath.Join(filepath.Dir(tempPath), "candidate-"+strings.TrimSuffix(vol, ":"), "UnityTemp"), nil
	}
	return uc
}

type fakeJunction struct {
	target string
}

type fakeForeignReparse struct {
	tag    uint32
	target string
}

type fakeUnityTempOps struct {
	junctions      map[string]fakeJunction
	foreign        map[string]fakeForeignReparse
	createErr      error
	createdTargets []string
}

func newFakeUnityTempOps() *fakeUnityTempOps {
	return &fakeUnityTempOps{
		junctions: map[string]fakeJunction{},
		foreign:   map[string]fakeForeignReparse{},
	}
}

func (f *fakeUnityTempOps) setJunction(link, target string) {
	f.junctions[filepath.Clean(link)] = fakeJunction{target: target}
}

func (f *fakeUnityTempOps) setForeignReparse(link string, tag uint32, target string) {
	f.foreign[filepath.Clean(link)] = fakeForeignReparse{tag: tag, target: target}
}

func (f *fakeUnityTempOps) inspect(path string) (unityTempInspect, error) {
	path = filepath.Clean(path)
	if j, ok := f.junctions[path]; ok {
		targetExist := false
		if strings.TrimSpace(j.target) != "" {
			_, err := os.Stat(j.target)
			targetExist = err == nil
		}
		return unityTempInspect{
			exists:      true,
			isDir:       true,
			isReparse:   true,
			reparseTag:  ioReparseTagMountPoint,
			target:      j.target,
			targetExist: targetExist,
		}, nil
	}
	if foreign, ok := f.foreign[path]; ok {
		return unityTempInspect{
			exists:     true,
			isDir:      true,
			isReparse:  true,
			reparseTag: foreign.tag,
			target:     foreign.target,
		}, nil
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return unityTempInspect{}, nil
		}
		return unityTempInspect{}, err
	}
	return unityTempInspect{exists: true, isDir: info.IsDir()}, nil
}

func (f *fakeUnityTempOps) createJunction(link, target string) error {
	f.createdTargets = append(f.createdTargets, target)
	if f.createErr != nil {
		return f.createErr
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	f.setJunction(link, target)
	return nil
}

func (f *fakeUnityTempOps) removeJunction(link string) error {
	link = filepath.Clean(link)
	if _, ok := f.junctions[link]; !ok {
		return os.ErrNotExist
	}
	delete(f.junctions, link)
	return nil
}

func (f *fakeUnityTempOps) mkdirAll(path string) error {
	return os.MkdirAll(path, 0o755)
}

func (f *fakeUnityTempOps) rename(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}

func (f *fakeUnityTempOps) remove(path string) error {
	return os.Remove(path)
}

func (f *fakeUnityTempOps) removeAllPlainDir(path string) error {
	if _, ok := f.junctions[filepath.Clean(path)]; ok {
		return errors.New("refusing RemoveAll on junction")
	}
	return os.RemoveAll(path)
}
