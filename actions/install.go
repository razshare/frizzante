package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Install(
	c context.Context, h *history.Component,
	g, bun string,
) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "mod", "tidy") {
		h.Failure("could not install go packages")
		return
	}
	if !commands.Run(c, h, "", os.Environ(), g, "get", "./...") {
		h.Failure("could not install go packages")
		return
	}
	h.Success("go packages installed")
	if files.IsDirectory("app") {
		if !commands.Run(c, h, "app", os.Environ(), bun, "install") {
			h.Failure("could not install app packages")
			return
		}
		h.Success("app packages installed")
	}
	ok = true
	return
}
