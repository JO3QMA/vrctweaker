//go:build !windows

package desktop

import (
	"fmt"
	"os/exec"
)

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
