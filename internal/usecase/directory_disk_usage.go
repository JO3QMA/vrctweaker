package usecase

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/infrastructure/diskusage"
)

// Directory disk usage kinds (Wails API).
const (
	DiskUsageKindCache   = "cache"
	DiskUsageKindPicture = "picture"
)

const cacheSizeMinGB = 30

const bytesPerGB = int64(1_000_000_000)

// Sentinel message strings for directory disk usage (sync with frontend diskUsageErrors.ts).
const (
	MsgDiskUsageInvalidKind   = "disk usage invalid kind"
	MsgDiskUsagePathMissing   = "disk usage path does not exist"
	MsgDiskUsageNotDirectory  = "disk usage path is not a directory"
	MsgDiskUsagePermission    = "disk usage permission denied"
	MsgDiskUsageFailed        = "disk usage failed"
	MsgDiskUsageResolveFailed = "disk usage resolve failed"
)

var (
	ErrDiskUsageInvalidKind   = errors.New(MsgDiskUsageInvalidKind)
	ErrDiskUsagePathMissing   = errors.New(MsgDiskUsagePathMissing)
	ErrDiskUsageNotDirectory  = errors.New(MsgDiskUsageNotDirectory)
	ErrDiskUsagePermission    = errors.New(MsgDiskUsagePermission)
	ErrDiskUsageFailed        = errors.New(MsgDiskUsageFailed)
	ErrDiskUsageResolveFailed = errors.New(MsgDiskUsageResolveFailed)
)

// DirectoryDiskUsageDTO is returned to the Config UI.
// When Error is set, ResolvedPath is still populated when path resolution succeeded.
type DirectoryDiskUsageDTO struct {
	ResolvedPath     string `json:"resolvedPath"`
	DirectoryBytes   int64  `json:"directoryBytes"`
	LimitBytes       *int64 `json:"limitBytes,omitempty"`
	VolumeTotalBytes int64  `json:"volumeTotalBytes"`
	VolumeFreeBytes  int64  `json:"volumeFreeBytes"`
	Error            string `json:"error,omitempty"`
}

// DirByteSizer measures directory size on disk.
type DirByteSizer interface {
	DirSize(path string) (int64, error)
}

// VolumeByteSpacer reports volume total and free bytes for a path.
type VolumeByteSpacer interface {
	VolumeBytes(path string) (total, free int64, err error)
}

// DirectoryDiskUsageUseCase resolves VRChat paths and measures disk usage.
type DirectoryDiskUsageUseCase struct {
	readConfig     func() (*vrchatconfig.VRChatConfig, error)
	defaultCache   func() (string, error)
	defaultPicture func() (string, error)
	dirSize        DirByteSizer
	volume         VolumeByteSpacer
}

// NewDirectoryDiskUsageUseCase wires disk usage queries against saved config.json.
func NewDirectoryDiskUsageUseCase(
	readConfig func() (*vrchatconfig.VRChatConfig, error),
	defaultCache func() (string, error),
	defaultPicture func() (string, error),
	dirSize DirByteSizer,
	volume VolumeByteSpacer,
) *DirectoryDiskUsageUseCase {
	return &DirectoryDiskUsageUseCase{
		readConfig:     readConfig,
		defaultCache:   defaultCache,
		defaultPicture: defaultPicture,
		dirSize:        dirSize,
		volume:         volume,
	}
}

// Get returns directory and volume usage for kind (cache or picture).
func (uc *DirectoryDiskUsageUseCase) Get(kind string) (DirectoryDiskUsageDTO, error) {
	kind = strings.TrimSpace(strings.ToLower(kind))
	if kind != DiskUsageKindCache && kind != DiskUsageKindPicture {
		return DirectoryDiskUsageDTO{}, ErrDiskUsageInvalidKind
	}
	cfg, err := uc.readConfig()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg = &vrchatconfig.VRChatConfig{}
		} else {
			log.Printf("disk usage: read config: %v", err)
			return DirectoryDiskUsageDTO{}, ErrDiskUsageFailed
		}
	}
	resolved, err := uc.resolvePath(kind, cfg)
	if err != nil {
		return DirectoryDiskUsageDTO{}, err
	}

	dto := DirectoryDiskUsageDTO{ResolvedPath: resolved}
	if kind == DiskUsageKindCache {
		limit := effectiveCacheLimitBytes(cfg)
		dto.LimitBytes = &limit
	}

	dirBytes, dirErr := uc.dirSize.DirSize(resolved)
	if dirErr != nil {
		dto.Error = mapDirSizeErrCode(dirErr)
	} else {
		dto.DirectoryBytes = dirBytes
	}

	total, free, volErr := uc.volume.VolumeBytes(resolved)
	if volErr != nil {
		log.Printf("disk usage: volume for %s: %v", resolved, volErr)
		if dto.Error == "" {
			dto.Error = volumeErrCode(volErr)
		}
		return dto, nil
	}
	dto.VolumeTotalBytes = total
	dto.VolumeFreeBytes = free
	return dto, nil
}

func effectiveCacheLimitBytes(cfg *vrchatconfig.VRChatConfig) int64 {
	gb := cacheSizeMinGB
	if cfg != nil && cfg.CacheSize >= cacheSizeMinGB {
		gb = cfg.CacheSize
	}
	return int64(gb) * bytesPerGB
}

func (uc *DirectoryDiskUsageUseCase) resolvePath(kind string, cfg *vrchatconfig.VRChatConfig) (string, error) {
	if cfg == nil {
		cfg = &vrchatconfig.VRChatConfig{}
	}
	var raw string
	var def func() (string, error)
	if kind == DiskUsageKindCache {
		raw = strings.TrimSpace(cfg.CacheDirectory)
		def = uc.defaultCache
	} else {
		raw = strings.TrimSpace(cfg.PictureOutputFolder)
		def = uc.defaultPicture
	}
	if raw != "" {
		abs, err := filepath.Abs(filepath.Clean(raw))
		if err != nil {
			log.Printf("disk usage: abs path: %v", err)
			return "", ErrDiskUsageResolveFailed
		}
		return abs, nil
	}
	if def == nil {
		return "", ErrDiskUsageResolveFailed
	}
	p, err := def()
	if err != nil {
		log.Printf("disk usage: default path: %v", err)
		return "", ErrDiskUsageResolveFailed
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		log.Printf("disk usage: abs default: %v", err)
		return "", ErrDiskUsageResolveFailed
	}
	return abs, nil
}

func mapDirSizeErrCode(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, os.ErrNotExist) {
		return MsgDiskUsagePathMissing
	}
	if errors.Is(err, os.ErrPermission) {
		return MsgDiskUsagePermission
	}
	if errors.Is(err, diskusage.ErrNotDirectory) {
		return MsgDiskUsageNotDirectory
	}
	log.Printf("disk usage: dir size: %v", err)
	return MsgDiskUsageFailed
}

func volumeErrCode(err error) string {
	if errors.Is(err, os.ErrPermission) {
		return MsgDiskUsagePermission
	}
	return MsgDiskUsageFailed
}
