package caches

import (
	"fmt"
	"path/filepath"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Init(
	failure console.Failure, success console.Success,
	fromFileName, toDirectoryName string,
) (ok bool) {
	ext := filepath.Ext(fromFileName)
	if ext == ".zip" {
		if err := files.UnzipFile(fromFileName, toDirectoryName); err != nil {
			failure(err.Error())
			return
		}
	} else {
		local := filepath.Join(toDirectoryName, filepath.Base(toDirectoryName)+ext)
		if err := files.CopyFile(fromFileName, local); err != nil {
			failure(err.Error())
			return
		}
	}
	success(fmt.Sprintf("%s installed", toDirectoryName))
	ok = true
	return
}
