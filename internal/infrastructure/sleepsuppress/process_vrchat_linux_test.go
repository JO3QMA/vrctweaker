//go:build linux

package sleepsuppress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxVRChatChecker_detectsComm(t *testing.T) {
	root := t.TempDir()
	writeProc(t, root, "42", "VRChat.exe", "")

	got, err := linuxVRChatChecker{procRoot: root}.VRChatRunning()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected VRChat.exe comm to count as running")
	}
}

func TestLinuxVRChatChecker_detectsCmdline(t *testing.T) {
	root := t.TempDir()
	writeProc(t, root, "7", "wine64-preloader", "Z:\\home\\steamuser\\VRChat.exe\x00--foo")

	got, err := linuxVRChatChecker{procRoot: root}.VRChatRunning()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected VRChat.exe in cmdline to count as running")
	}
}

func TestLinuxVRChatChecker_ignoresCmdlineSubstring(t *testing.T) {
	root := t.TempDir()
	writeProc(t, root, "3", "backup", "/tmp/VRChat.exe.bak")

	got, err := linuxVRChatChecker{procRoot: root}.VRChatRunning()
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("cmdline substring must not count as VRChat.exe")
	}
}

func TestLinuxVRChatChecker_ignoresUnrelatedProcesses(t *testing.T) {
	root := t.TempDir()
	writeProc(t, root, "1", "steam", "/usr/bin/steam")
	writeProc(t, root, "2", "vrchat-tweaker", "/usr/bin/vrchat-tweaker")

	got, err := linuxVRChatChecker{procRoot: root}.VRChatRunning()
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("unrelated processes must not count as VRChat")
	}
}

func TestLinuxVRChatChecker_skipsUnreadableEntries(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "99"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeProc(t, root, "100", "VRChat.exe", "")

	got, err := linuxVRChatChecker{procRoot: root}.VRChatRunning()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("readable VRChat.exe should still be detected")
	}
}

func TestLinuxVRChatChecker_missingProcRootIsError(t *testing.T) {
	_, err := linuxVRChatChecker{procRoot: filepath.Join(t.TempDir(), "missing")}.VRChatRunning()
	if err == nil {
		t.Fatal("missing proc root should return an error")
	}
}

func writeProc(t *testing.T, root, pid, comm, cmdline string) {
	t.Helper()
	dir := filepath.Join(root, pid)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(comm+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cmdline != "" {
		if err := os.WriteFile(filepath.Join(dir, "cmdline"), []byte(cmdline), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
