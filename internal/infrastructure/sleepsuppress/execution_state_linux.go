//go:build linux

package sleepsuppress

import (
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

const inhibitStopTimeout = 2 * time.Second

type linuxExecutionState struct {
	mu         sync.Mutex
	inhibitBin string
	cmd        *exec.Cmd
	done       chan struct{}
}

// NewExecutionState inhibits idle sleep via systemd-inhibit on Linux.
func NewExecutionState() ExecutionState {
	return &linuxExecutionState{inhibitBin: "systemd-inhibit"}
}

func (s *linuxExecutionState) SetSuppress(on bool) error {
	if !on {
		return s.stop()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inhibitAliveLocked() {
		return nil
	}
	s.cmd = nil
	s.done = nil
	bin := s.inhibitBin
	if bin == "" {
		bin = "systemd-inhibit"
	}
	if _, err := exec.LookPath(bin); err != nil {
		return fmt.Errorf("systemd-inhibit is not available: %w", err)
	}
	cmd := exec.Command(bin, "--what=idle:sleep", "--who=vrchat-tweaker", "--why=VRChat is running", "--mode=block", "sleep", "infinity")
	// Pdeathsig clears the inhibit lock if this process dies without a normal stop.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start systemd-inhibit: %w", err)
	}
	done := make(chan struct{})
	s.cmd = cmd
	s.done = done
	go func() {
		_ = cmd.Wait()
		// Close before taking the mutex so SetSuppress can see the exit
		// without reading ProcessState, which Wait writes unsynchronized.
		close(done)
		s.mu.Lock()
		if s.cmd == cmd {
			s.cmd = nil
			s.done = nil
		}
		s.mu.Unlock()
	}()
	return nil
}

func (s *linuxExecutionState) inhibitAliveLocked() bool {
	if s.cmd == nil || s.cmd.Process == nil || s.done == nil {
		return false
	}
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

func (s *linuxExecutionState) stop() error {
	s.mu.Lock()
	cmd := s.cmd
	done := s.done
	s.cmd = nil
	s.done = nil
	s.mu.Unlock()
	if cmd == nil || cmd.Process == nil || done == nil || inhibitExited(done) {
		return nil
	}
	signalInhibit(cmd, syscall.SIGTERM)
	timer := time.NewTimer(inhibitStopTimeout)
	defer timer.Stop()
	select {
	case <-done:
		return nil
	case <-timer.C:
	}
	if inhibitExited(done) {
		return nil
	}
	signalInhibit(cmd, syscall.SIGKILL)
	killTimer := time.NewTimer(inhibitStopTimeout)
	defer killTimer.Stop()
	select {
	case <-done:
	case <-killTimer.C:
	}
	return nil
}

func inhibitExited(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func signalInhibit(cmd *exec.Cmd, sig syscall.Signal) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err == nil && pgid > 1 {
		_ = syscall.Kill(-pgid, sig)
		return
	}
	if sig == syscall.SIGKILL {
		_ = cmd.Process.Kill()
		return
	}
	_ = cmd.Process.Signal(sig)
}
