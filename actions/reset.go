package actions

import (
	"fmt"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/files"
	"github.com/razshare/frizzante/v2/paths"
	"github.com/razshare/frizzante/v2/tui/history"
)

func Reset(h *history.Component) (ok bool) {
	var err error
	var ca string
	if ca, err = paths.Cache(); err != nil {
		h.Failure(err.Error())
		return
	}
	if files.IsDirectory(ca) {
		if err = os.RemoveAll(ca); err != nil {
			h.Failure(err.Error())
			return
		}
		h.Success(fmt.Sprintf("%s deleted", ca))
	} else {
		h.Info(fmt.Sprintf("%s not found", ca))
	}
	ok = true
	return
}
