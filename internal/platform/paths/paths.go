// Package paths resolves OS-specific application and VRChat filesystem locations.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrProtonVRChatNotFound reports that no Steam Proton prefix for VRChat was detected.
var ErrProtonVRChatNotFound = errors.New("VRChat Proton prefix not found")

const vrchatSteamAppID = "438100"

// AppDataDir returns the directory for VRChat Tweaker application data (SQLite, tray icon, etc.).
func AppDataDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "vrchat-tweaker"), nil
}

// VRChatDataDir returns the directory that holds config.json (LocalLow/VRChat/VRChat on Windows).
func VRChatDataDir() (string, error) {
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		return filepath.Join(filepath.Dir(dir), "LocalLow", "VRChat", "VRChat"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("user home: %w", err)
	}
	if runtime.GOOS == "linux" {
		if dataDir, _, ok := detectProtonVRChat(home); ok {
			return dataDir, nil
		}
	}
	return filepath.Join(home, ".local", "share", "VRChat", "VRChat"), nil
}

// VRChatConfigPath returns the path to VRChat's config.json.
func VRChatConfigPath() (string, error) {
	dir, err := VRChatDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// VRChatConfigPathOrFallback returns VRChatConfigPath or ./config.json when resolution fails.
func VRChatConfigPathOrFallback() string {
	p, err := VRChatConfigPath()
	if err != nil {
		return filepath.Join(".", "config.json")
	}
	return p
}

// VRChatLocalPlayerModerationsDir returns …/LocalLow/VRChat/VRChat/LocalPlayerModerations.
func VRChatLocalPlayerModerationsDir() (string, error) {
	dir, err := VRChatDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "LocalPlayerModerations"), nil
}

// DefaultVRChatOutputLogDir returns the default directory watched for output_log files.
func DefaultVRChatOutputLogDir() string {
	p, err := VRChatConfigPath()
	if err != nil {
		return ""
	}
	return filepath.Dir(p)
}

// DefaultVRChatPictureFolder returns the conventional VRChat picture folder.
// On Linux with a detected Proton prefix this is …/users/steamuser/Pictures/VRChat.
func DefaultVRChatPictureFolder() (string, error) {
	if os.Getenv("LOCALAPPDATA") == "" && runtime.GOOS == "linux" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("user home: %w", err)
		}
		if _, prefix, ok := detectProtonVRChat(home); ok {
			return filepath.Join(prefix, "drive_c", "users", "steamuser", "Pictures", "VRChat"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Pictures", "VRChat"), nil
}

// VRChatRoamingAppDataDir returns the Roaming AppData directory VRChat/yt-dlp see.
// Windows uses APPDATA. Linux uses the Proton prefix Roaming folder when detected.
func VRChatRoamingAppDataDir() (string, error) {
	// Linux Proton VRChat reads the prefix Roaming folder. A host APPDATA value
	// (Wine/tooling env) must not redirect Cookie linkage away from that prefix.
	if runtime.GOOS == "linux" && os.Getenv("LOCALAPPDATA") == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("user home: %w", err)
		}
		if _, prefix, ok := detectProtonVRChat(home); ok {
			return filepath.Join(prefix, "drive_c", "users", "steamuser", "AppData", "Roaming"), nil
		}
		return "", ErrProtonVRChatNotFound
	}
	if dir := os.Getenv("APPDATA"); dir != "" {
		return dir, nil
	}
	return "", fmt.Errorf("VRChat roaming AppData directory not found")
}

type protonCandidate struct {
	dataDir string
	prefix  string
	score   int
}

func detectProtonVRChat(home string) (dataDir, prefix string, ok bool) {
	var best protonCandidate
	for _, lib := range steamLibraryRoots(home) {
		pfx := filepath.Join(lib, "steamapps", "compatdata", vrchatSteamAppID, "pfx")
		candidateData := filepath.Join(pfx, "drive_c", "users", "steamuser", "AppData", "LocalLow", "VRChat", "VRChat")
		score := protonDataScore(candidateData, pfx)
		if score == 0 {
			continue
		}
		if score > best.score {
			best = protonCandidate{dataDir: candidateData, prefix: pfx, score: score}
		}
	}
	if best.score == 0 {
		return "", "", false
	}
	return best.dataDir, best.prefix, true
}

func protonDataScore(dataDir, prefix string) int {
	if fileExists(filepath.Join(dataDir, "config.json")) || hasOutputLog(dataDir) {
		return 3
	}
	if dirExists(dataDir) {
		return 2
	}
	if dirExists(prefix) {
		return 1
	}
	return 0
}

func hasOutputLog(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "output_log") && strings.HasSuffix(name, ".txt") {
			return true
		}
	}
	return false
}

func steamLibraryRoots(home string) []string {
	seeds := []string{
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
	}
	seen := map[string]struct{}{}
	var out []string
	add := func(p string) {
		p = filepath.Clean(p)
		if p == "" || p == "." {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	for _, seed := range seeds {
		add(seed)
		for _, extra := range parseLibraryFolders(filepath.Join(seed, "steamapps", "libraryfolders.vdf")) {
			add(extra)
		}
	}
	return out
}

func parseLibraryFolders(vdfPath string) []string {
	data, err := os.ReadFile(vdfPath)
	if err != nil {
		return nil
	}
	var paths []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, `"path"`) {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(line, `"path"`))
		rest = strings.Trim(rest, `"`)
		rest = strings.TrimSpace(rest)
		// VDF escapes a backslash as two backslashes: "D:\\SteamLibrary".
		rest = strings.ReplaceAll(rest, `\\`, `\`)
		if rest != "" {
			paths = append(paths, rest)
		}
	}
	return paths
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info != nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info != nil && info.IsDir()
}
