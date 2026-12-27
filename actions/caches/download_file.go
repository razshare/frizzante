package caches

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func DownloadFile(h *history.Component, url string) (fileName string, ok bool) {
	var err error
	if fileName, err = CreateFileName(url); err != nil {
		return
	}
	if !files.IsFile(fileName) {
		h.Info(fmt.Sprintf("downloading %s", url))
		if err = files.DownloadFile(url, fileName); err != nil {
			h.Failure(err.Error())
			return
		}
		h.Success("download completed")
	}
	ok = true
	return
}
