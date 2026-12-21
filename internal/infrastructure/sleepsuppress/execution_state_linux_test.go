//go:build linux

package sleepsuppress

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestLinuxExecutionState_missingBinaryReturnsError(t *testing.T) {
	es := linuxExecutionState{inhibitBin: filepath.Join(t.TempDir(), "missing-systemd-inhibit")}
	if err := es.SetSuppress(true); err == nil {
		t.Fatal("missing systemd-inhibit should return an error")
	}
}

func TestLinuxExecutionState_startsAndStopsInhibitProcess(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "systemd-inhibit")
	script := "#!/bin/sh\ntrap 'exit 0' TERM INT\nwhile true; do sleep 0.1; done\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	es := &linuxExecutionState{inhibitBin: bin}
	if err := es.SetSuppress(true); err != nil {
		t.Fatalf("SetSuppress(true): %v", err)
	}
	if es.cmd == nil || es.cmd.Process == nil {
		t.Fatal("expected inhibit process to be running")
	}
	pid := es.cmd.Process.Pid

	if err := es.SetSuppress(true); err != nil {
		t.Fatalf("second SetSuppress(true): %v", err)
	}
	if es.cmd.Process.Pid != pid {
		t.Fatal("second enable should keep the same inhibit process")
	}

	if err := es.SetSuppress(false); err != nil {
		t.Fatalf("SetSuppress(false): %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("inhibit process should stop after disable")
}
