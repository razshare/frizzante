package actions

import (
	"os"
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/actions/caches"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/platforms"
)

func GenerateBun(
	h *history.Component,
	bun string,
) (ok bool) {
	p := platforms.Detect()
	var url string
	switch p {
	case platforms.DarwinArm64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-darwin-aarch64.zip"
	case platforms.DarwinAmd64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-darwin-x64.zip"
	case platforms.LinuxArm64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-linux-aarch64.zip"
	case platforms.LinuxAmd64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-linux-x64.zip"
	case platforms.WindowsArm64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-windows-x64-baseline.zip"
	case platforms.WindowsAmd64:
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.5.0/bun-windows-x64-baseline.zip"
	}
	var d bool
	var f string
	var err error
	if f, d = caches.DownloadFile(h, url); !d {
		return
	}
	if !caches.Init(h, f, filepath.Dir(bun)) {
		return
	}
	switch p {
	case platforms.DarwinArm64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-darwin-aarch64", "bun"), bun)
	case platforms.DarwinAmd64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-darwin-x64", "bun"), bun)
	case platforms.LinuxArm64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-linux-aarch64", "bun"), bun)
	case platforms.LinuxAmd64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-linux-x64", "bun"), bun)
	case platforms.WindowsArm64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline", "bun.exe"), bun)
	case platforms.WindowsAmd64:
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline", "bun.exe"), bun)
	}
	if err != nil {
		h.Failure(err.Error())
		return
	}
	switch p {
	case platforms.DarwinArm64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-darwin-aarch64"))
	case platforms.DarwinAmd64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-darwin-x64"))
	case platforms.LinuxArm64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-linux-aarch64"))
	case platforms.LinuxAmd64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-linux-x64"))
	case platforms.WindowsArm64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline"))
	case platforms.WindowsAmd64:
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline"))
	}
	if err != nil {
		h.Failure(err.Error())
		return
	}
	if p != platforms.WindowsArm64 && p != platforms.WindowsAmd64 && filepath.Separator != '\\' {
		if err = syscall.Chmod(bun, 0755); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	ok = true
	return
}
