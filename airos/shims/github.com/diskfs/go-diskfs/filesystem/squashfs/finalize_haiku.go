//go:build haiku

package squashfs

import (
	"os"
	"syscall"
)

func getDeviceNumbers(path string) (major, minor uint32, err error) {
	stat := syscall.Stat_t{}
	err = syscall.Stat(path, &stat)
	if err != nil {
		return 0, 0, err
	}
	return uint32(stat.Rdev) / 256, uint32(stat.Rdev) % 256, nil
}

func getFileProperties(fi os.FileInfo) (links, uid, gid uint32) {
	if sys := fi.Sys(); sys != nil {
		if stat, ok := sys.(*syscall.Stat_t); ok {
			links = uint32(stat.Nlink)
			uid = stat.Uid
			gid = stat.Gid
		}
	}
	return links, uid, gid
}
