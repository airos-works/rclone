//go:build haiku
// +build haiku

package open

import (
	"os/exec"
)

// Haiku's open(1) hands a file or URL to the preferred application for
// its type, which for http(s) URLs is the default browser.
const haikuOpen = "/bin/open"

func open(input string) *exec.Cmd {
	return exec.Command(haikuOpen, input)
}

func openWith(input string, appName string) *exec.Cmd {
	return exec.Command(appName, input)
}
