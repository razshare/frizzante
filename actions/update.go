package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/tui/commands"
	"github.com/razshare/frizzante/v2/tui/history"
)

func Update(c context.Context, h *history.Component, g, bun string) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "get", "-u", "./...") {
		return
	}
	if !commands.Run(c, h, "", os.Environ(), g, "mod", "tidy") {
		return
	}
	if !commands.Run(c, h, "app", os.Environ(), bun, "update") {
		return
	}
	h.Success("packages updated")
	ok = true
	return
}
