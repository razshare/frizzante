package actions

import (
	"fmt"
	"os"

	"github.com/razshare/frizzante/v2/cli/paths"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Reset(hst *history.Component) (ok bool) {
	var err error
	var cache string
	if cache, err = paths.Cache(); err != nil {
		hst.Failure(err.Error())
		return
	}
	if files.IsDirectory(cache) {
		if err = os.RemoveAll(cache); err != nil {
			hst.Failure(err.Error())
			return
		}
		hst.Success(fmt.Sprintf("%s deleted", cache))
	} else {
		hst.Info(fmt.Sprintf("%s not found", cache))
	}
	ok = true
	return
}
