package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/tui/commands"
	"github.com/razshare/frizzante/v2/tui/history"
)

func Test(
	c context.Context, h *history.Component,
	g string,
) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "test", "./...") {
		return
	}
	ok = true
	return
}
