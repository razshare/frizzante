package caches

import (
	"fmt"
	"path/filepath"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Init(
	h *history.Component,
	fromFileName, toDirectoryName string,
) (ok bool) {
	ext := filepath.Ext(fromFileName)
	if ext == ".zip" {
		if err := files.UnzipFile(fromFileName, toDirectoryName); err != nil {
			h.Failure(err.Error())
			return
		}
	} else {
		local := filepath.Join(toDirectoryName, filepath.Base(toDirectoryName)+ext)
		if err := files.CopyFile(fromFileName, local); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	h.Success(fmt.Sprintf("%s installed", toDirectoryName))
	ok = true
	return
}
