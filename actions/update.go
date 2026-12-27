package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Update(c context.Context, h *history.Component, g, bun string) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "get", "-u", "./...") {
		return
	}
	if !commands.Run(c, h, "", os.Environ(), g, "mod", "tidy") {
		return
	}
	if files.IsDirectory("app") {
		if !commands.Run(c, h, "app", os.Environ(), bun, "update") {
			return
		}
	}
	h.Success("packages updated")
	ok = true
	return
}
