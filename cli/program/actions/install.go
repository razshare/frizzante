package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Install(
	failure console.Failure, info console.Info, success console.Success,
	g, bun string,
) (ok bool) {
	if !commands.Run(context.Background(), failure, info, "", os.Environ(), g, "mod", "tidy") {
		failure("could not install go packages")
		return
	}
	if !commands.Run(context.Background(), failure, info, "", os.Environ(), g, "get", "./...") {
		failure("could not install go packages")
		return
	}
	success("go packages installed")
	if !commands.Run(context.Background(), failure, info, "app", os.Environ(), bun, "install") {
		failure("could not install app packages")
		return
	}
	success("app packages installed")
	ok = true
	return
}
