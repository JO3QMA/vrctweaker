//go:build linux

package sleepsuppress

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
)

type linuxExecutionState struct {
	mu         sync.Mutex
	inhibitBin string
	cmd        *exec.Cmd
}

// NewExecutionState inhibits idle sleep via systemd-inhibit on Linux.
func NewExecutionState() ExecutionState {
	return &linuxExecutionState{inhibitBin: "systemd-inhibit"}
}

func (s *linuxExecutionState) SetSuppress(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !on {
		return s.stopLocked()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		return nil
	}
	bin := s.inhibitBin
	if bin == "" {
		bin = "systemd-inhibit"
	}
	if _, err := exec.LookPath(bin); err != nil {
		if _, statErr := os.Stat(bin); statErr != nil {
			return fmt.Errorf("systemd-inhibit is not available: %w", err)
		}
	}
	cmd := exec.Command(bin, "--what=idle:sleep", "--who=vrchat-tweaker", "--why=VRChat is running", "--mode=block", "sleep", "infinity")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start systemd-inhibit: %w", err)
	}
	s.cmd = cmd
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func (s *linuxExecutionState) stopLocked() error {
	if s.cmd == nil || s.cmd.Process == nil {
		s.cmd = nil
		return nil
	}
	pgid, err := syscall.Getpgid(s.cmd.Process.Pid)
	if err == nil {
		_ = syscall.Kill(-pgid, syscall.SIGTERM)
	} else {
		_ = s.cmd.Process.Signal(syscall.SIGTERM)
	}
	s.cmd = nil
	return nil
}
