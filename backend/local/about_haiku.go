//go:build haiku

package local

import (
	"context"
	"fmt"
	"os"

	"github.com/rclone/rclone/fs"
	"golang.org/x/sys/unix"
)

// About gets quota information
func (f *Fs) About(ctx context.Context) (*fs.Usage, error) {
	var s unix.Statvfs_t
	err := unix.Statvfs(f.root, &s)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fs.ErrorDirNotFound
		}
		return nil, fmt.Errorf("failed to read disk usage: %w", err)
	}
	bs := int64(s.Frsize)
	usage := &fs.Usage{
		Total: fs.NewUsageValue(bs * s.Blocks),             // quota of bytes that can be used
		Used:  fs.NewUsageValue(bs * (s.Blocks - s.Bfree)), // bytes in use
		Free:  fs.NewUsageValue(bs * s.Bavail),             // bytes which can be uploaded before reaching the quota
	}
	return usage, nil
}

// check interface
var _ fs.Abouter = &Fs{}
