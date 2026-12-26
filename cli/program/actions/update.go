package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Update(ctx context.Context, hst *history.Component, g, bun string) (ok bool) {
	if !commands.Run(ctx, hst, "", os.Environ(), g, "get", "-u", "./...") {
		return
	}
	if !commands.Run(ctx, hst, "", os.Environ(), g, "mod", "tidy") {
		return
	}
	if !commands.Run(ctx, hst, "app", os.Environ(), bun, "update") {
		return
	}
	hst.Success("packages updated")
	ok = true
	return
}
