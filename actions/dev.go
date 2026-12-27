package actions

import (
	"context"
	"embed"
	"os"
	"sync"

	"github.com/razshare/frizzante/v2/commands"
	"github.com/razshare/frizzante/v2/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
)

func Dev(
	c context.Context,
	h *history.Component,
	air, bun string, efs embed.FS,
) (ok bool) {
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
	if !files.IsFile(".air.toml") {
		if !GenerateAir(h, air) {
			return
		}
	}
	grp.Go(func() { commands.Run(c, h, "", append(os.Environ(), "DEV=1"), air) })
	grp.Wait()
	ok = true
	return
}
