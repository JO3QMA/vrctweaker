//go:build linux

package sleepsuppress

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const vrchatProcessName = "VRChat.exe"

type linuxVRChatChecker struct {
	procRoot string
}

// NewVRChatProcessChecker looks for VRChat.exe, including Proton/Wine processes.
func NewVRChatProcessChecker() ProcessChecker {
	return linuxVRChatChecker{procRoot: "/proc"}
}

func (c linuxVRChatChecker) VRChatRunning() (bool, error) {
	root := c.procRoot
	if root == "" {
		root = "/proc"
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return false, fmt.Errorf("read proc: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, convErr := strconv.Atoi(entry.Name()); convErr != nil {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if processLooksLikeVRChat(dir) {
			return true, nil
		}
	}
	return false, nil
}

func processLooksLikeVRChat(procDir string) bool {
	if comm, err := os.ReadFile(filepath.Join(procDir, "comm")); err == nil {
		if strings.EqualFold(strings.TrimSpace(string(comm)), vrchatProcessName) {
			return true
		}
	}
	cmdline, err := os.ReadFile(filepath.Join(procDir, "cmdline"))
	if err != nil {
		return false
	}
	for _, arg := range bytes.Split(cmdline, []byte{0}) {
		base := filepath.Base(strings.ReplaceAll(string(arg), `\`, "/"))
		if strings.EqualFold(base, vrchatProcessName) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(string(cmdline)), strings.ToLower(vrchatProcessName))
}
