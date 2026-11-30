// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build haiku

package term

import "golang.org/x/sys/unix"

// Haiku serves termios through tcgetattr/tcsetattr; the x/sys/unix shim
// maps these requests to them.
const ioctlReadTermios = unix.TCGETS
const ioctlWriteTermios = unix.TCSETS
