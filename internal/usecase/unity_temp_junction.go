package usecase

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/pkg/pathutil"
)

const (
	UnityTempKindNormal      = "normal"
	UnityTempKindJunction    = "junction"
	UnityTempKindBroken      = "broken"
	UnityTempKindOther       = "other"
	UnityTempKindUnsupported = "unsupported"

	UnityTempUnavailableCacheUnset      = "cache_unset"
	UnityTempUnavailableCacheUnreadable = "cache_unreadable"
	UnityTempUnavailableUnsafeCache     = "unsafe_cache"
	UnityTempUnavailableSameDrive       = "same_drive"
	UnityTempUnavailableUnsupported     = "unsupported"

	ioReparseTagMountPoint = 0xA0000003

	unityTempBackupSuffix = ".vrctweaker-bak"
)

// Sentinel message strings for Unity Temp junction (must stay in sync with frontend).
const (
	MsgUnityTempUnsupported   = "unity temp junction unsupported"
	MsgUnityTempVRChatRunning = "unity temp vrchat is running"
	MsgUnityTempCacheUnset    = "unity temp cache directory unset"
	MsgUnityTempSameDrive     = "unity temp same drive"
	MsgUnityTempNotJunction   = "unity temp is not a junction"
	MsgUnityTempUnsafePath    = "unity temp path is unsafe"
	MsgUnityTempFailed        = "unity temp junction failed"
	MsgUnityTempRestoreFailed = "unity temp restore failed"
)

var (
	ErrUnityTempUnsupported   = errors.New(MsgUnityTempUnsupported)
	ErrUnityTempVRChatRunning = errors.New(MsgUnityTempVRChatRunning)
	ErrUnityTempCacheUnset    = errors.New(MsgUnityTempCacheUnset)
	ErrUnityTempSameDrive     = errors.New(MsgUnityTempSameDrive)
	ErrUnityTempNotJunction   = errors.New(MsgUnityTempNotJunction)
	ErrUnityTempUnsafePath    = errors.New(MsgUnityTempUnsafePath)
	ErrUnityTempFailed        = errors.New(MsgUnityTempFailed)
	ErrUnityTempRestoreFailed = errors.New(MsgUnityTempRestoreFailed)
)

// UnityTempJunctionStatus is the frontend-facing LocalLow\Unity\Temp state.
type UnityTempJunctionStatus struct {
	Supported         bool   `json:"supported"`
	Kind              string `json:"kind"`
	TempPath          string `json:"tempPath"`
	TargetPath        string `json:"targetPath"`
	CandidatePath     string `json:"candidatePath"`
	Available         bool   `json:"available"`
	UnavailableReason string `json:"unavailableReason"`
	VRChatRunning     bool   `json:"vrchatRunning"`
}

type unityTempInspect struct {
	exists      bool
	isDir       bool
	isReparse   bool
	reparseTag  uint32
	target      string
	targetExist bool
}

type unityTempOps interface {
	inspect(path string) (unityTempInspect, error)
	createJunction(link, target string) error
	removeJunction(link string) error
	mkdirAll(path string) error
	rename(oldPath, newPath string) error
	remove(path string) error
	removeAllPlainDir(path string) error
}

// UnityTempJunctionUseCase moves LocalLow\Unity\Temp onto the cache drive via a junction.
type UnityTempJunctionUseCase struct {
	readConfig    func() (*vrchatconfig.VRChatConfig, error)
	running       VRChatRunningChecker
	tempDir       func() (string, error)
	ops           unityTempOps
	supported     bool
	volumeOf      func(string) string
	candidatePath func(string) (string, error)
}

// NewUnityTempJunctionUseCase wires Unity Temp junction operations.
func NewUnityTempJunctionUseCase(
	readConfig func() (*vrchatconfig.VRChatConfig, error),
	running VRChatRunningChecker,
	tempDir func() (string, error),
) *UnityTempJunctionUseCase {
	return &UnityTempJunctionUseCase{
		readConfig:    readConfig,
		running:       running,
		tempDir:       tempDir,
		ops:           newOSUnityTempOps(),
		supported:     unityTempJunctionSupported(),
		volumeOf:      windowsVolumeName,
		candidatePath: unityTempCandidatePath,
	}
}

func (uc *UnityTempJunctionUseCase) isSupported() bool {
	return uc != nil && uc.supported
}

// Status reports LocalLow\Unity\Temp and whether a same-drive junction can be created.
func (uc *UnityTempJunctionUseCase) Status() (UnityTempJunctionStatus, error) {
	out := UnityTempJunctionStatus{
		Kind:              UnityTempKindUnsupported,
		UnavailableReason: UnityTempUnavailableUnsupported,
	}
	if !uc.isSupported() {
		return out, nil
	}
	out.Supported = true
	out.Kind = UnityTempKindNormal
	out.UnavailableReason = ""

	tempPath, err := uc.resolveTempPath()
	if err != nil {
		log.Printf("unity temp: resolve temp path: %v", err)
		return UnityTempJunctionStatus{}, ErrUnityTempFailed
	}
	out.TempPath = tempPath

	info, err := uc.ops.inspect(tempPath)
	if err != nil {
		log.Printf("unity temp: inspect: %v", err)
		return UnityTempJunctionStatus{}, ErrUnityTempFailed
	}
	kind, target := classifyUnityTempInspect(info)
	out.Kind = kind
	out.TargetPath = target

	cacheDir, cacheErr := uc.savedCacheDirectory()
	if cacheErr != nil {
		log.Printf("unity temp: saved cache directory: %v", cacheErr)
		out.Available = false
		out.UnavailableReason = unityTempCacheUnavailableReason(cacheErr)
	} else if cacheDir == "" {
		out.Available = false
		out.UnavailableReason = UnityTempUnavailableCacheUnset
	} else {
		candidate, candErr := uc.candidatePath(cacheDir)
		if candErr != nil {
			log.Printf("unity temp: candidate path: %v", candErr)
			out.Available = false
			out.UnavailableReason = unityTempCacheUnavailableReason(candErr)
		} else {
			out.CandidatePath = candidate
			if unityTempSameDriveVol(uc.volumeOf(tempPath), uc.volumeOf(cacheDir)) {
				out.Available = false
				out.UnavailableReason = UnityTempUnavailableSameDrive
			} else {
				out.Available = true
			}
		}
	}
	if kind == UnityTempKindOther {
		out.Available = false
	}

	if uc.running != nil {
		running, runErr := uc.running.VRChatRunning()
		if runErr != nil {
			log.Printf("unity temp: check vrchat running: %v", runErr)
		} else {
			out.VRChatRunning = running
		}
	}
	return out, nil
}

// Create replaces LocalLow\Unity\Temp with a junction on the cache drive.
func (uc *UnityTempJunctionUseCase) Create() error {
	if !uc.isSupported() {
		return ErrUnityTempUnsupported
	}
	if err := uc.ensureVRChatNotRunning(); err != nil {
		return err
	}
	tempPath, dest, err := uc.resolveCreatePaths()
	if err != nil {
		return err
	}

	info, err := uc.ops.inspect(tempPath)
	if err != nil {
		log.Printf("unity temp: inspect before create: %v", err)
		return ErrUnityTempFailed
	}
	kind, target := classifyUnityTempInspect(info)
	if kind == UnityTempKindJunction && pathutil.Equal(target, dest) && info.targetExist {
		return nil
	}
	if info.exists && !info.isDir && !info.isReparse {
		return ErrUnityTempUnsafePath
	}
	if kind == UnityTempKindOther {
		return ErrUnityTempNotJunction
	}

	if err := uc.ensureVRChatNotRunning(); err != nil {
		return err
	}

	if err := uc.ops.mkdirAll(dest); err != nil {
		log.Printf("unity temp: mkdir dest: %v", err)
		return ErrUnityTempFailed
	}

	switch kind {
	case UnityTempKindJunction, UnityTempKindBroken:
		if err := uc.ops.removeJunction(tempPath); err != nil {
			log.Printf("unity temp: remove existing junction: %v", err)
			return ErrUnityTempFailed
		}
		if err := uc.ops.createJunction(tempPath, dest); err != nil {
			log.Printf("unity temp: recreate junction: %v", err)
			if strings.TrimSpace(target) == "" {
				log.Printf("unity temp: previous junction target is empty")
				return ErrUnityTempRestoreFailed
			}
			if restoreErr := uc.ops.createJunction(tempPath, target); restoreErr != nil {
				log.Printf("unity temp: restore previous junction: %v", restoreErr)
				return ErrUnityTempRestoreFailed
			}
			return ErrUnityTempFailed
		}
		return nil
	default:
		return uc.createFromNormal(tempPath, dest, info.exists)
	}
}

func (uc *UnityTempJunctionUseCase) createFromNormal(tempPath, dest string, exists bool) error {
	bak := tempPath + unityTempBackupSuffix
	moved := false
	if exists {
		bakInfo, bakErr := uc.ops.inspect(bak)
		if bakErr != nil {
			log.Printf("unity temp: inspect backup: %v", bakErr)
			return ErrUnityTempFailed
		}
		if bakInfo.exists {
			if bakInfo.isReparse || !bakInfo.isDir {
				return ErrUnityTempFailed
			}
			if err := uc.ops.removeAllPlainDir(bak); err != nil {
				log.Printf("unity temp: remove leftover backup: %v", err)
				return ErrUnityTempFailed
			}
		}
		if err := uc.ops.rename(tempPath, bak); err != nil {
			log.Printf("unity temp: rename temp to backup: %v", err)
			return ErrUnityTempFailed
		}
		moved = true
	} else if err := uc.ops.mkdirAll(filepath.Dir(tempPath)); err != nil {
		log.Printf("unity temp: mkdir temp parent: %v", err)
		return ErrUnityTempFailed
	}

	if err := uc.ops.createJunction(tempPath, dest); err != nil {
		log.Printf("unity temp: create junction: %v", err)
		if moved {
			_ = uc.ops.remove(tempPath)
			if restoreErr := uc.ops.rename(bak, tempPath); restoreErr != nil {
				log.Printf("unity temp: restore backup: %v", restoreErr)
				return ErrUnityTempRestoreFailed
			}
		}
		return ErrUnityTempFailed
	}
	if moved {
		if err := uc.ops.removeAllPlainDir(bak); err != nil {
			log.Printf("unity temp: cleanup backup: %v", err)
			// Junction is already in place; leftover backup is recoverable by the user.
		}
	}
	return nil
}

// Remove deletes only the Unity Temp junction and restores an empty folder.
func (uc *UnityTempJunctionUseCase) Remove() error {
	if !uc.isSupported() {
		return ErrUnityTempUnsupported
	}
	if err := uc.ensureVRChatNotRunning(); err != nil {
		return err
	}
	tempPath, err := uc.resolveTempPath()
	if err != nil {
		log.Printf("unity temp: resolve temp path: %v", err)
		return ErrUnityTempFailed
	}
	info, err := uc.ops.inspect(tempPath)
	if err != nil {
		log.Printf("unity temp: inspect before remove: %v", err)
		return ErrUnityTempFailed
	}
	kind, _ := classifyUnityTempInspect(info)
	if kind != UnityTempKindJunction && kind != UnityTempKindBroken {
		return ErrUnityTempNotJunction
	}
	if err := uc.ensureVRChatNotRunning(); err != nil {
		return err
	}
	if err := uc.ops.removeJunction(tempPath); err != nil {
		log.Printf("unity temp: remove junction: %v", err)
		return ErrUnityTempFailed
	}
	if err := uc.ops.mkdirAll(tempPath); err != nil {
		log.Printf("unity temp: restore empty temp: %v", err)
		return ErrUnityTempRestoreFailed
	}
	return nil
}

func (uc *UnityTempJunctionUseCase) resolveTempPath() (string, error) {
	if uc.tempDir == nil {
		return "", ErrUnityTempFailed
	}
	p, err := uc.tempDir()
	if err != nil {
		return "", err
	}
	if rejectErr := rejectUnityTempPath(p); rejectErr != nil {
		return "", rejectErr
	}
	abs, absErr := filepath.Abs(filepath.Clean(p))
	if absErr != nil {
		return "", absErr
	}
	return abs, nil
}

func (uc *UnityTempJunctionUseCase) savedCacheDirectory() (string, error) {
	if uc.readConfig == nil {
		return "", nil
	}
	cfg, err := uc.readConfig()
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		log.Printf("unity temp: read vrchat config: %v", err)
		return "", ErrUnityTempFailed
	}
	if cfg == nil {
		return "", nil
	}
	p := strings.TrimSpace(cfg.CacheDirectory)
	if p == "" {
		return "", nil
	}
	if rejectErr := rejectUnityTempPath(p); rejectErr != nil {
		return "", rejectErr
	}
	clean := filepath.Clean(p)
	// Keep Windows drive paths intact when tests run on a non-Windows host.
	if windowsVolumeName(p) != "" || windowsVolumeName(clean) != "" {
		return strings.ReplaceAll(clean, "/", `\`), nil
	}
	abs, err := filepath.Abs(clean)
	if err != nil {
		log.Printf("unity temp: abs cache_directory: %v", err)
		return "", ErrUnityTempFailed
	}
	return abs, nil
}

func (uc *UnityTempJunctionUseCase) resolveCreatePaths() (string, string, error) {
	tempPath, err := uc.resolveTempPath()
	if err != nil {
		log.Printf("unity temp: resolve temp path: %v", err)
		return "", "", ErrUnityTempFailed
	}
	cacheDir, err := uc.savedCacheDirectory()
	if err != nil {
		return "", "", err
	}
	if cacheDir == "" {
		return "", "", ErrUnityTempCacheUnset
	}
	if unityTempSameDriveVol(uc.volumeOf(tempPath), uc.volumeOf(cacheDir)) {
		return "", "", ErrUnityTempSameDrive
	}
	dest, err := uc.candidatePath(cacheDir)
	if err != nil {
		if errors.Is(err, ErrUnityTempUnsafePath) {
			return "", "", err
		}
		log.Printf("unity temp: candidate: %v", err)
		return "", "", ErrUnityTempFailed
	}
	if err := rejectUnityTempPath(dest); err != nil {
		return "", "", err
	}
	if pathutil.Equal(tempPath, dest) {
		return "", "", ErrUnityTempUnsafePath
	}
	if isUnityTempVolumeRoot(dest) {
		return "", "", ErrUnityTempUnsafePath
	}
	if pathContains(tempPath, dest) || pathContains(dest, tempPath) {
		return "", "", ErrUnityTempUnsafePath
	}
	return tempPath, dest, nil
}

func (uc *UnityTempJunctionUseCase) ensureVRChatNotRunning() error {
	if uc.running == nil {
		return nil
	}
	running, err := uc.running.VRChatRunning()
	if err != nil {
		log.Printf("unity temp: check vrchat running: %v", err)
		return ErrUnityTempFailed
	}
	if running {
		return ErrUnityTempVRChatRunning
	}
	return nil
}

func classifyUnityTempInspect(info unityTempInspect) (kind, target string) {
	if !info.exists {
		return UnityTempKindNormal, ""
	}
	if info.isReparse {
		if info.reparseTag != ioReparseTagMountPoint || isUnityTempVolumeMountTarget(info.target) {
			return UnityTempKindOther, info.target
		}
		if info.targetExist {
			return UnityTempKindJunction, info.target
		}
		return UnityTempKindBroken, info.target
	}
	if info.isDir {
		return UnityTempKindNormal, ""
	}
	return UnityTempKindOther, ""
}

func isWindowsDriveVolume(vol string) bool {
	if len(vol) != 2 || vol[1] != ':' {
		return false
	}
	d := vol[0]
	return (d >= 'A' && d <= 'Z') || (d >= 'a' && d <= 'z')
}

func stripWindowsExtendedPrefix(path string) string {
	p := path
	if len(p) >= 8 && strings.EqualFold(p[:8], `\\?\UNC\`) {
		return `\\` + p[8:]
	}
	if len(p) >= 4 && (strings.EqualFold(p[:4], `\\?\`) || strings.EqualFold(p[:4], `\\.\`)) {
		return p[4:]
	}
	return p
}

func windowsVolumeName(path string) string {
	p := strings.TrimSpace(path)
	if p == "" {
		return ""
	}
	p = strings.ReplaceAll(p, "/", `\`)
	p = stripWindowsExtendedPrefix(p)
	if len(p) >= 2 && p[1] == ':' {
		d := p[0]
		if (d >= 'A' && d <= 'Z') || (d >= 'a' && d <= 'z') {
			return strings.ToUpper(p[:1]) + ":"
		}
	}
	if strings.HasPrefix(p, `\\`) {
		rest := strings.TrimPrefix(p, `\\`)
		parts := strings.Split(rest, `\`)
		if len(parts) >= 2 && parts[0] != "" && parts[1] != "" {
			return `\\` + parts[0] + `\` + parts[1]
		}
	}
	if vol := filepath.VolumeName(path); vol != "" {
		return vol
	}
	return ""
}

func unityTempCacheUnavailableReason(err error) string {
	if errors.Is(err, ErrUnityTempUnsafePath) {
		return UnityTempUnavailableUnsafeCache
	}
	return UnityTempUnavailableCacheUnreadable
}

func normalizeJunctionTarget(target string) string {
	t := strings.TrimSpace(target)
	for _, prefix := range []string{`\??\UNC\`, `\\?\UNC\`} {
		if len(t) >= len(prefix) && strings.EqualFold(t[:len(prefix)], prefix) {
			return `\\` + t[len(prefix):]
		}
	}
	t = strings.TrimPrefix(t, `\??\`)
	t = strings.TrimPrefix(t, `\\?\`)
	return t
}

func unityTempCandidatePath(cacheDir string) (string, error) {
	if err := rejectUnityTempPath(cacheDir); err != nil {
		return "", err
	}
	vol := windowsVolumeName(cacheDir)
	if !isWindowsDriveVolume(vol) {
		return "", ErrUnityTempUnsafePath
	}
	return vol + `\VRChatTweaker\UnityTemp`, nil
}

func isUnityTempVolumeMountTarget(target string) bool {
	t := strings.TrimSpace(strings.ReplaceAll(target, "/", `\`))
	t = stripWindowsExtendedPrefix(t)
	t = strings.TrimPrefix(t, `\??\`)
	t = strings.TrimLeft(t, `\`)
	return len(t) >= 7 && strings.EqualFold(t[:7], "Volume{")
}

func unityTempSameDrive(a, b string) bool {
	return unityTempSameDriveVol(windowsVolumeName(a), windowsVolumeName(b))
}

func unityTempSameDriveVol(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return strings.EqualFold(a, b)
}

func rejectUnityTempPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return ErrUnityTempUnsafePath
	}
	if strings.ContainsAny(path, "\n\r") {
		return ErrUnityTempUnsafePath
	}
	for _, seg := range strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == '\\'
	}) {
		if seg == ".." {
			return ErrUnityTempUnsafePath
		}
	}
	return nil
}

func isUnityTempVolumeRoot(path string) bool {
	vol := windowsVolumeName(path)
	if vol == "" {
		return isVolumeRoot(path)
	}
	rest := strings.TrimPrefix(strings.ReplaceAll(path, "/", `\`), vol)
	rest = strings.Trim(rest, `\`)
	return rest == ""
}

func pathContains(parent, child string) bool {
	p := strings.TrimRight(strings.ReplaceAll(filepath.Clean(parent), "/", `\`), `\`)
	c := strings.TrimRight(strings.ReplaceAll(filepath.Clean(child), "/", `\`), `\`)
	if p == "" || c == "" {
		return false
	}
	if strings.EqualFold(p, c) {
		return true
	}
	prefix := p + `\`
	return len(c) > len(p) && strings.EqualFold(c[:len(prefix)], prefix)
}
