package generations

import (
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/cli/caches"
	"github.com/razshare/frizzante/v2/platforms"
)

func Air(options AirOptions) (ok bool) {
	platform := platforms.Detect()
	var url string
	if platform == platforms.DarwinArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_darwin_arm64"
	} else if platform == platforms.DarwinAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_darwin_amd64"
	} else if platform == platforms.LinuxArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_linux_arm64"
	} else if platform == platforms.LinuxAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_linux_amd64"
	} else if platform == platforms.WindowsArm64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_windows_arm64.exe"
	} else if platform == platforms.WindowsAmd64 {
		url = "https://github.com/air-verse/air/releases/download/v1.62.0/air_1.62.0_windows_amd64.exe"
	}
	var err error
	var fileName string
	if fileName, err = caches.DownloadFile(caches.DownloadFileOptions{Url: url}); err != nil {
		options.Failure(err.Error())
		return
	}
	_ = fileName
	//if !caches.Init(caches.InstallOptions{
	//	FromFileName:    fileName,
	//	ToDirectoryName: filepath.Dir(options.Air),
	//}) {
	//	return
	//}
	if platform != platforms.WindowsArm64 && platform != platforms.WindowsAmd64 && filepath.Separator != '\\' {
		if err = syscall.Chmod(options.Air, 0755); err != nil {
			options.Failure(err.Error())
			return
		}
	}
	ok = true
	return
}
