package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Install(
	ctx context.Context,
	hst *history.Component,
	g, bun string,
) (ok bool) {
	if !commands.Run(ctx, hst, "", os.Environ(), g, "mod", "tidy") {
		hst.Failure("could not install go packages")
		return
	}
	if !commands.Run(ctx, hst, "", os.Environ(), g, "get", "./...") {
		hst.Failure("could not install go packages")
		return
	}
	hst.Success("go packages installed")
	if !commands.Run(ctx, hst, "app", os.Environ(), bun, "install") {
		hst.Failure("could not install app packages")
		return
	}
	hst.Success("app packages installed")
	ok = true
	return
}
