//go:build haiku

package local

import (
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/rclone/rclone/fs"
)

// Read the time specified from the os.FileInfo
func readTime(t timeType, fi os.FileInfo) time.Time {
	stat, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		fs.Debugf(nil, "didn't return Stat_t as expected")
		return fi.ModTime()
	}
	switch t {
	case aTime:
		return time.Unix(stat.Atim.Unix())
	case bTime:
		return time.Unix(stat.Crtim.Unix())
	case cTime:
		return time.Unix(stat.Ctim.Unix())
	}
	return fi.ModTime()
}

// Read the metadata from the file into metadata where possible
func (o *Object) readMetadataFromFile(m *fs.Metadata) (err error) {
	info, err := o.fs.lstat(o.path)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		fs.Debugf(o, "didn't return Stat_t as expected")
		return nil
	}
	m.Set("mode", fmt.Sprintf("%0o", stat.Mode))
	m.Set("uid", fmt.Sprintf("%d", stat.Uid))
	m.Set("gid", fmt.Sprintf("%d", stat.Gid))
	// Rdev is -1 for anything which isn't a device
	if fileType := stat.Mode & syscall.S_IFMT; fileType == syscall.S_IFBLK || fileType == syscall.S_IFCHR {
		m.Set("rdev", fmt.Sprintf("%x", uint32(stat.Rdev)))
	}
	setTime := func(key string, t syscall.Timespec) {
		m.Set(key, time.Unix(t.Unix()).Format(metadataTimeFormat))
	}
	// atime isn't read as BFS doesn't store it and returns the current time instead
	setTime("mtime", stat.Mtim)
	setTime("btime", stat.Crtim)
	return nil
}
