package usecase

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"vrchat-tweaker/internal/domain/launcher"
)

// ponytail:#129 domain LaunchProfileRepository removed; boundary stays usecase-local.
type launchProfileRepo interface {
	List(ctx context.Context) ([]*launcher.LaunchProfile, error)
	GetByID(ctx context.Context, id string) (*launcher.LaunchProfile, error)
	GetDefault(ctx context.Context) (*launcher.LaunchProfile, error)
	Save(ctx context.Context, p *launcher.LaunchProfile) error
	Delete(ctx context.Context, id string) error
}

// LauncherUseCase handles launch profile and VRChat launch logic.
type LauncherUseCase struct {
	repo launchProfileRepo
}

// NewLauncherUseCase creates a new LauncherUseCase.
func NewLauncherUseCase(repo launchProfileRepo) *LauncherUseCase {
	return &LauncherUseCase{repo: repo}
}

// ListProfiles returns all launch profiles.
func (uc *LauncherUseCase) ListProfiles(ctx context.Context) ([]*launcher.LaunchProfile, error) {
	return uc.repo.List(ctx)
}

// GetProfile returns a profile by ID.
func (uc *LauncherUseCase) GetProfile(ctx context.Context, id string) (*launcher.LaunchProfile, error) {
	return uc.repo.GetByID(ctx, id)
}

// GetDefaultProfile returns the default profile.
func (uc *LauncherUseCase) GetDefaultProfile(ctx context.Context) (*launcher.LaunchProfile, error) {
	return uc.repo.GetDefault(ctx)
}

// SaveProfile persists a profile.
func (uc *LauncherUseCase) SaveProfile(ctx context.Context, p *launcher.LaunchProfile) error {
	now := time.Now().UTC()
	if p.ID == "" {
		p.ID = uuid.New().String()
		p.CreatedAt = &now
	}
	p.UpdatedAt = &now
	return uc.repo.Save(ctx, p)
}

// DeleteProfile removes a profile.
func (uc *LauncherUseCase) DeleteProfile(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}

// LaunchVRChat runs VRChat with the given profile. vrchatPath and steamPath are optional overrides.
func (uc *LauncherUseCase) LaunchVRChat(ctx context.Context, profileID string, vrchatPath, steamPath, outputLogPath string) error {
	profile, err := uc.repo.GetByID(ctx, profileID)
	if err != nil {
		return err
	}
	if profile == nil {
		return fmt.Errorf("profile not found: %s", profileID)
	}
	return uc.LaunchWithArgs(ctx, profile.Arguments, vrchatPath, steamPath, outputLogPath)
}

// LaunchWithArgs runs VRChat with the given arguments string.
// Used when launching with current GUI state without saving first.
func (uc *LauncherUseCase) LaunchWithArgs(ctx context.Context, argsStr, vrchatPath, steamPath, outputLogPath string) error {
	args, err := uc.prepareLaunchArgs(ctx, parseLaunchArgs(argsStr), outputLogPath)
	if err != nil {
		return err
	}
	return uc.launchWithArgs(ctx, args, vrchatPath, steamPath)
}

// LaunchToWorld runs VRChat with the given profile and launches into the specified world.
// Uses vrchat://launch?id=<worldID> URL scheme. profileID may be empty to use default profile.
func (uc *LauncherUseCase) LaunchToWorld(ctx context.Context, profileID, worldID string, vrchatPath, steamPath, outputLogPath string) error {
	worldID = strings.TrimSpace(worldID)
	if worldID == "" {
		return fmt.Errorf("world_id is required for Join World")
	}
	profile, err := uc.getProfileByIDOrDefault(ctx, profileID)
	if err != nil {
		return err
	}
	baseArgs := BuildJoinWorldArgs(profile.Arguments, worldID)
	args, err := uc.prepareLaunchArgs(ctx, baseArgs, outputLogPath)
	if err != nil {
		return err
	}
	return uc.launchWithArgs(ctx, args, vrchatPath, steamPath)
}

// BuildJoinWorldArgs returns base launch args with vrchat://launch?id=<location> appended.
// ponytail: worldID param accepts wrld_* or a full VRChat instance key; rename when World join and Instance rejoin share a clearer name.
func BuildJoinWorldArgs(baseArgsStr string, worldID string) []string {
	base := parseLaunchArgs(baseArgsStr)
	joinURL := "vrchat://launch?id=" + strings.TrimSpace(worldID)
	return append(base, joinURL)
}

// prepareLaunchArgs returns args as-is (no pre-processing).
func (uc *LauncherUseCase) prepareLaunchArgs(ctx context.Context, args []string, outputLogPath string) ([]string, error) {
	return args, nil
}

func (uc *LauncherUseCase) getProfileByIDOrDefault(ctx context.Context, profileID string) (*launcher.LaunchProfile, error) {
	if profileID != "" {
		p, err := uc.repo.GetByID(ctx, profileID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, fmt.Errorf("profile not found: %s", profileID)
		}
		return p, nil
	}
	return uc.repo.GetDefault(ctx)
}

func (uc *LauncherUseCase) launchWithArgs(ctx context.Context, args []string, vrchatPath, steamPath string) error {
	if runtime.GOOS == "linux" {
		return uc.launchLinuxWithArgs(ctx, args, steamPath)
	}
	return uc.launchWindowsWithArgs(ctx, args, vrchatPath)
}

func (uc *LauncherUseCase) launchWindowsWithArgs(ctx context.Context, args []string, vrchatPath string) error {
	if vrchatPath == "" {
		vrchatPath = defaultVRChatPathWindows()
	}
	vrchatPath = resolveVRChatPathWindows(vrchatPath)
	if _, err := os.Stat(vrchatPath); err != nil {
		return fmt.Errorf("vrchat not found at %s: %w", vrchatPath, err)
	}

	cmd := exec.CommandContext(ctx, vrchatPath, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Start()
}

func (uc *LauncherUseCase) launchLinuxWithArgs(ctx context.Context, args []string, steamPath string) error {
	if steamPath == "" {
		steamPath = "steam"
	}
	// Validate executable before launch
	if _, err := exec.LookPath(steamPath); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("steam executable not found: %s (check steam_path_linux setting)", steamPath)
		}
		if errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("steam executable exists but has no execute permission: %s: %w", steamPath, err)
		}
		return fmt.Errorf("steam executable validation failed: %s: %w", steamPath, err)
	}
	steamArgs := append([]string{"-applaunch", "438100"}, args...)
	cmd := exec.CommandContext(ctx, steamPath, steamArgs...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("steam executable not found: %s", steamPath)
		}
		var pathErr *os.PathError
		if errors.As(err, &pathErr) && errors.Is(pathErr.Err, fs.ErrPermission) {
			return fmt.Errorf("permission denied when launching Steam: %s: %w", steamPath, err)
		}
		return fmt.Errorf("failed to launch Steam (%s): %w", steamPath, err)
	}
	return nil
}

// parseLaunchArgs parses a command-line argument string into a slice, supporting
// quoted values (single and double quotes) so arguments with spaces are preserved.
func parseLaunchArgs(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	var cur []rune
	inDouble := false
	inSingle := false
	for _, r := range s {
		switch {
		case inDouble:
			if r == '"' {
				inDouble = false
				out = append(out, string(cur))
				cur = nil
			} else {
				cur = append(cur, r)
			}
		case inSingle:
			if r == '\'' {
				inSingle = false
				out = append(out, string(cur))
				cur = nil
			} else {
				cur = append(cur, r)
			}
		case r == '"':
			inDouble = true
			cur = nil
		case r == '\'':
			inSingle = true
			cur = nil
		case unicode.IsSpace(r):
			if len(cur) > 0 {
				out = append(out, string(cur))
				cur = nil
			}
		default:
			cur = append(cur, r)
		}
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func defaultVRChatPathWindows() string {
	// Use launch.exe (not VRChat.exe). Running VRChat.exe directly causes offline testing mode.
	// launch.exe is the proper entry point that connects to VRChat servers.
	return "C:\\Program Files (x86)\\Steam\\steamapps\\common\\VRChat\\launch.exe"
}

// resolveVRChatPathWindows converts VRChat.exe path to launch.exe when applicable,
// so VRChat starts online instead of in offline testing mode.
func resolveVRChatPathWindows(path string) string {
	if path == "" {
		return path
	}
	trimmed := strings.TrimRight(path, `/\`)
	base := windowsPathBaseName(trimmed)
	if !strings.EqualFold(base, "VRChat.exe") {
		return path
	}
	dir := trimmed[:len(trimmed)-len(base)]
	dir = strings.TrimRight(dir, `/\`)
	if dir == "" {
		return "launch.exe"
	}
	sep := `\`
	if idx := strings.LastIndexAny(trimmed, `/\`); idx >= 0 {
		sep = trimmed[idx : idx+1]
	}
	return dir + sep + "launch.exe"
}

// windowsPathBaseName returns the final path segment, treating both \ and / as separators.
func windowsPathBaseName(path string) string {
	path = strings.TrimRight(path, `/\`)
	if i := strings.LastIndexAny(path, `/\`); i >= 0 {
		return path[i+1:]
	}
	return path
}
