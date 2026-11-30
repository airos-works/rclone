//go:build haiku

package diskusage

import (
	"golang.org/x/sys/unix"
)

// New returns the disk status for dir.
//
// May return Unsupported error if it doesn't work on this platform.
func New(dir string) (info Info, err error) {
	var statfs unix.Statvfs_t
	err = unix.Statvfs(dir, &statfs)
	if err != nil {
		return info, err
	}
	info.Free = uint64(statfs.Bfree) * statfs.Frsize
	info.Available = uint64(statfs.Bavail) * statfs.Frsize
	info.Total = uint64(statfs.Blocks) * statfs.Frsize
	return info, nil
}
