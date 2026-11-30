//go:build haiku

package afero

import (
	"syscall"
)

// BADFD is the error for an invalid file descriptor; Haiku has no EBADFD.
const BADFD = syscall.EBADF
