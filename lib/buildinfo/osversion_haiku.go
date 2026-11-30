//go:build haiku

package buildinfo

import (
	"strings"
	"syscall"
)

// GetOSVersion returns OS version, kernel and bitness
func GetOSVersion() (osVersion, osKernel string) {
	var uts syscall.Utsname
	if err := syscall.Uname(&uts); err != nil {
		return "", ""
	}
	toString := func(in []int8) string {
		var out strings.Builder
		for _, c := range in {
			if c == 0 {
				break
			}
			out.WriteByte(byte(c))
		}
		return out.String()
	}

	osVersion = strings.ToLower(toString(uts.Sysname[:]))
	if release := toString(uts.Release[:]); release != "" {
		osVersion += " " + release
	}
	arch := toString(uts.Machine[:])
	if strings.HasSuffix(arch, "64") {
		osVersion += " (64 bit)"
	}

	// The version is the revision followed by the build date
	osKernel, _, _ = strings.Cut(toString(uts.Version[:]), " ")
	if osKernel != "" && arch != "" {
		osKernel += " (" + arch + ")"
	}
	return osVersion, osKernel
}
