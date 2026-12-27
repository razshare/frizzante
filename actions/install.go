package actions

import (
	"context"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Install(
	c context.Context, h *history.Component,
	g, bun string,
) (ok bool) {
	if !InstallGo(c, h, g) {
		return
	}
	if files.IsDirectory("app") {
		if !InstallApp(c, h, bun) {
			return
		}
	}
	ok = true
	return
}
