package actions

import (
	"context"
	"os"
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Dev(
	c context.Context,
	h *history.Component,
	air, bun string,
) (ok bool) {
	if !files.IsFile(".air.toml") {
		h.Failure(".air.toml is missing")
		return
	}
	var grp sync.WaitGroup
	if files.IsDirectory("app") {
		grp.Go(func() {
			commands.Run(
				c, h, "app", append(os.Environ(), "DEV=1"), bun,
				"x", "vite", "build", "--logLevel=info", "--outDir=dist/client", "--emptyOutDir=true", "--watch", "--bypass-lock",
			)
		})
		grp.Go(func() {
			commands.Run(
				c, h, "app", append(os.Environ(), "DEV=1"), bun,
				"x", "vite", "build", "--logLevel=info", "--outDir=dist/server", "--emptyOutDir=true", "--ssr=app.server.ts", "--watch", "--bypass-lock",
			)
		})
	}
	grp.Go(func() { commands.Run(c, h, "", append(os.Environ(), "DEV=1"), air) })
	grp.Wait()
	ok = true
	return
}
