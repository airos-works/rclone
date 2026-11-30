// Copyright 2013 @atotto. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build haiku

package clipboard

import (
	"errors"
	"os/exec"
	"strings"
)

// Haiku ships a clipboard(1) command that reads and writes the system
// clipboard.
const clipboardCmd = "clipboard"

var errMissingCommand = errors.New("clipboard is not supported on Haiku without the clipboard command")

func init() {
	if _, err := exec.LookPath(clipboardCmd); err != nil {
		Unsupported = true
	}
}

func readAll() (string, error) {
	if Unsupported {
		return "", errMissingCommand
	}
	out, err := exec.Command(clipboardCmd, "--print").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func writeAll(text string) error {
	if Unsupported {
		return errMissingCommand
	}
	cmd := exec.Command(clipboardCmd, "--stdin")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
