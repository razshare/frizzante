package platforms

import (
	"runtime"
	"strings"
)

// Detect automatically detects the current platform.
//
// If the current platform doesn't match any of the allowed platforms, Detect falls back to Linux.
func Detect() (plt Platform) {
	val := runtime.GOOS + "/" + runtime.GOARCH
	if strings.ToLower(val) == "linux/amd64" {
		plt = LinuxAmd64
		return
	}
	if strings.ToLower(val) == "linux/arm64" {
		plt = LinuxArm64
		return
	}
	if strings.ToLower(val) == "darwin/arm64" {
		plt = DarwinArm64
		return
	}
	if strings.ToLower(val) == "darwin/amd64" {
		plt = DarwinAmd64
		return
	}
	if strings.ToLower(val) == "windows/arm64" {
		plt = WindowsArm64
		return
	}
	if strings.ToLower(val) == "windows/amd64" {
		plt = WindowsAmd64
		return
	}
	plt = Unknown
	return
}
