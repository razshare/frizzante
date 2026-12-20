package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Install(
	ctx context.Context,
	h *history.Component,
	g, bun string,
) (ok bool) {
	if !commands.Run(ctx, h, "", os.Environ(), g, "mod", "tidy") {
		h.Failure("could not install go packages")
		return
	}
	if !commands.Run(ctx, h, "", os.Environ(), g, "get", "./...") {
		h.Failure("could not install go packages")
		return
	}
	h.Success("go packages installed")
	if !commands.Run(ctx, h, "app", os.Environ(), bun, "install") {
		h.Failure("could not install app packages")
		return
	}
	h.Success("app packages installed")
	ok = true
	return
}
