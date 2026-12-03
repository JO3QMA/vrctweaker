package usecase

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/domain/vrchatconfig"
)

type fakeDirSizer struct {
	bytes int64
	err   error
}

func (f fakeDirSizer) DirSize(_ string) (int64, error) {
	return f.bytes, f.err
}

type fakeVolume struct {
	total, free int64
	err         error
}

func (f fakeVolume) VolumeBytes(_ string) (total, free int64, err error) {
	return f.total, f.free, f.err
}

func TestDirectoryDiskUsage_resolveCacheDefault(t *testing.T) {
	t.Parallel()
	cacheDefault := filepath.Join(t.TempDir(), "Cache-WindowsPlayer")
	uc := NewDirectoryDiskUsageUseCase(
		func() (*vrchatconfig.VRChatConfig, error) {
			return &vrchatconfig.VRChatConfig{}, nil
		},
		func() (string, error) { return cacheDefault, nil },
		func() (string, error) { return "", errors.New("no picture") },
		fakeDirSizer{bytes: 100},
		fakeVolume{total: 500e9, free: 200e9},
	)
	dto, err := uc.Get(DiskUsageKindCache)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want, _ := filepath.Abs(cacheDefault)
	if dto.ResolvedPath != want {
		t.Fatalf("resolved %q want %q", dto.ResolvedPath, want)
	}
	if dto.DirectoryBytes != 100 {
		t.Fatalf("directory bytes %d", dto.DirectoryBytes)
	}
	if dto.LimitBytes == nil || *dto.LimitBytes != 30*bytesPerGB {
		t.Fatalf("limit bytes %v", dto.LimitBytes)
	}
}

func TestDirectoryDiskUsage_cacheSizeClamp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	uc := NewDirectoryDiskUsageUseCase(
		func() (*vrchatconfig.VRChatConfig, error) {
			return &vrchatconfig.VRChatConfig{CacheDirectory: dir, CacheSize: 5}, nil
		},
		nil,
		nil,
		fakeDirSizer{},
		fakeVolume{total: 1, free: 1},
	)
	dto, err := uc.Get(DiskUsageKindCache)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if *dto.LimitBytes != 30*bytesPerGB {
		t.Fatalf("limit %d want 30GB", *dto.LimitBytes)
	}
}

func TestDirectoryDiskUsage_errors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tests := []struct {
		name    string
		dirErr  error
		volErr  error
		kind    string
		wantErr error
	}{
		{"missing dir", os.ErrNotExist, nil, DiskUsageKindPicture, ErrDiskUsagePathMissing},
		{"permission dir", os.ErrPermission, nil, DiskUsageKindPicture, ErrDiskUsagePermission},
		{"invalid kind", nil, nil, "yt-dlp", ErrDiskUsageInvalidKind},
		{"vol permission", nil, os.ErrPermission, DiskUsageKindPicture, ErrDiskUsagePermission},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewDirectoryDiskUsageUseCase(
				func() (*vrchatconfig.VRChatConfig, error) {
					return &vrchatconfig.VRChatConfig{PictureOutputFolder: dir}, nil
				},
				nil,
				nil,
				fakeDirSizer{err: tt.dirErr},
				fakeVolume{err: tt.volErr},
			)
			_, err := uc.Get(tt.kind)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err %v want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDirectoryDiskUsage_pictureNoLimit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	uc := NewDirectoryDiskUsageUseCase(
		func() (*vrchatconfig.VRChatConfig, error) {
			return &vrchatconfig.VRChatConfig{PictureOutputFolder: dir}, nil
		},
		nil,
		nil,
		fakeDirSizer{bytes: 42},
		fakeVolume{total: 100, free: 50},
	)
	dto, err := uc.Get(DiskUsageKindPicture)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if dto.LimitBytes != nil {
		t.Fatalf("expected no limit, got %v", dto.LimitBytes)
	}
}
