package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func InstallGo(
	c context.Context, h *history.Component,
	g string,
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
	ok = true
	return
}
