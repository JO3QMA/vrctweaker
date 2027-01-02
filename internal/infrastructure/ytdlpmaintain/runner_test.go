package ytdlpmaintain

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestRun_reappliesWhenMaintainAndVRChat(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var n atomic.Int32
	settings := func(context.Context) (bool, error) { return true, nil }
	proc := func() (bool, error) { return true, nil }
	reapply := func(context.Context) error {
		n.Add(1)
		return nil
	}
	toolsDir := func() (string, error) { return dir, nil }

	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, 50*time.Millisecond, settings, proc, reapply, toolsDir)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if n.Load() >= 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if n.Load() < 1 {
		t.Fatal("expected at least one reapply")
	}

	// Simulate rollback file write
	before := n.Load()
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp.exe"), []byte("bundled"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if n.Load() > before {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if n.Load() <= before {
		t.Fatal("expected reapply after tools write")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not exit")
	}
}

func TestRun_skipsWhenMaintainOff(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	var n atomic.Int32
	_ = Run(
		ctx,
		30*time.Millisecond,
		func(context.Context) (bool, error) { return false, nil },
		func() (bool, error) { return true, nil },
		func(context.Context) error {
			n.Add(1)
			return nil
		},
		func() (string, error) { return dir, nil },
	)
	if n.Load() != 0 {
		t.Fatalf("reapply count %d", n.Load())
	}
}
