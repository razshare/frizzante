package actions

import (
	"path/filepath"

	"github.com/razshare/frizzante/v2/actions/caches"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/platforms"
)

func GenerateSqlc(h *history.Component, sqlc string) (ok bool) {
	p := platforms.Detect()
	var url string
	if p == platforms.DarwinArm64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_darwin_arm64.zip"
	} else if p == platforms.DarwinAmd64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_darwin_amd64.zip"
	} else if p == platforms.LinuxArm64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_linux_arm64.zip"
	} else if p == platforms.LinuxAmd64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_linux_amd64.zip"
	} else if p == platforms.WindowsArm64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_windows_amd64.zip"
	} else if p == platforms.WindowsAmd64 {
		url = "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_windows_amd64.zip"
	}
	var d bool
	var f string
	if f, d = caches.DownloadFile(h, url); !d {
		return
	}
	if !caches.Init(h, f, filepath.Dir(sqlc)) {
		return
	}
	ok = true
	return
}
