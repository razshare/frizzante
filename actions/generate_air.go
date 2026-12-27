package actions

import (
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/actions/caches"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/platforms"
)

func GenerateAir(
	h *history.Component,
	air string,
) (ok bool) {
	p := platforms.Detect()
	var url string
	if p == platforms.DarwinArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_darwin_arm64"
	} else if p == platforms.DarwinAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_darwin_amd64"
	} else if p == platforms.LinuxArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_linux_arm64"
	} else if p == platforms.LinuxAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_linux_amd64"
	} else if p == platforms.WindowsArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_windows_arm64.exe"
	} else if p == platforms.WindowsAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.68.0/air_1.68.0_windows_amd64.exe"
	}
	var d bool
	var f string
	var err error
	if f, d = caches.DownloadFile(h, url); !d {
		return
	}
	if !caches.Init(h, f, filepath.Dir(air)) {
		return
	}
	if p != platforms.WindowsArm64 && p != platforms.WindowsAmd64 && filepath.Separator != '\\' {
		if err = syscall.Chmod(air, 0755); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	ok = true
	return
}
