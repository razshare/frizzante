package actions

import (
	"os"
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/cli/caches"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
	"github.com/razshare/frizzante/v2/platforms"
)

func GenerateBun(
	failure console.Failure, success console.Success,
	bun string,
) (ok bool) {
	platform := platforms.Detect()
	var url string
	if platform == platforms.DarwinArm64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-darwin-aarch64.zip"
	} else if platform == platforms.DarwinAmd64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-darwin-x64.zip"
	} else if platform == platforms.LinuxArm64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-linux-aarch64.zip"
	} else if platform == platforms.LinuxAmd64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-linux-x64.zip"
	} else if platform == platforms.WindowsArm64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-windows-x64-baseline.zip"
	} else if platform == platforms.WindowsAmd64 {
		url = "https://github.com/oven-sh/bun/releases/download/bun-v1.3.13/bun-windows-x64-baseline.zip"
	}
	var err error
	var fileName string
	if fileName, err = caches.DownloadFile(caches.DownloadFileOptions{Url: url}); err != nil {
		failure(err.Error())
		return
	}
	if !caches.Init(failure, success, fileName, filepath.Dir(bun)) {
		return
	}
	if platform == platforms.DarwinArm64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-darwin-aarch64", "bun"), bun)
	} else if platform == platforms.DarwinAmd64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-darwin-x64", "bun"), bun)
	} else if platform == platforms.LinuxArm64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-linux-aarch64", "bun"), bun)
	} else if platform == platforms.LinuxAmd64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-linux-x64", "bun"), bun)
	} else if platform == platforms.WindowsArm64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline", "bun.exe"), bun)
	} else if platform == platforms.WindowsAmd64 {
		err = files.Move(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline", "bun.exe"), bun)
	}
	if err != nil {
		failure(err.Error())
		return
	}
	if platform == platforms.DarwinArm64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-darwin-aarch64"))
	} else if platform == platforms.DarwinAmd64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-darwin-x64"))
	} else if platform == platforms.LinuxArm64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-linux-aarch64"))
	} else if platform == platforms.LinuxAmd64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-linux-x64"))
	} else if platform == platforms.WindowsArm64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline"))
	} else if platform == platforms.WindowsAmd64 {
		err = os.Remove(filepath.Join(filepath.Dir(bun), "bun-windows-x64-baseline"))
	}
	if err != nil {
		failure(err.Error())
		return
	}
	if platform != platforms.WindowsArm64 && platform != platforms.WindowsAmd64 && filepath.Separator != '\\' {
		if err = syscall.Chmod(bun, 0755); err != nil {
			failure(err.Error())
			return
		}
	}
	ok = true
	return
}
