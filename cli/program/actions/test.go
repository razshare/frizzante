package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func Test(
	ctx context.Context, hst *history.Component,
	g string,
) (ok bool) {
	if !commands.Run(ctx, hst, "", os.Environ(), g, "test", "./...") {
		return
	}
	ok = true
	return
}
