//go:build !windows

package desktop

import (
	"fmt"
	"os/exec"
)

// revealWindowsExec is implemented on Windows in shell_open_reveal_windows.go.
// This test-only explorer stub lets Linux CI exercise reveal argument wiring.
func revealWindowsExec(abs string) error {
	arg := "/select," + abs
	cmd := exec.Command("explorer", arg)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("reveal in file manager: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
