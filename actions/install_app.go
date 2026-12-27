package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func InstallApp(
	c context.Context, h *history.Component,
	bun string,
) (ok bool) {
	if !commands.Run(c, h, "app", os.Environ(), bun, "install") {
		h.Failure("could not install app packages")
		return
	}
	h.Success("app packages installed")
	ok = true
	return
}
