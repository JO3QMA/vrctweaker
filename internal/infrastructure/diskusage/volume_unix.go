//go:build linux || darwin

package diskusage

import (
	"fmt"
	"syscall"
)

func volumeBytes(path string) (total, free int64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, 0, fmt.Errorf("statfs: %w", err)
	}
	bsize := int64(stat.Bsize)
	total = int64(stat.Blocks) * bsize
	free = int64(stat.Bavail) * bsize
	return total, free, nil
}
