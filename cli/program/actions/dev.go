package actions

import (
	"context"
	"embed"
	"os"
	"sync"

	"github.com/razshare/frizzante/v2/cli/generations"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Dev(
	ctx context.Context,
	h *history.Component,
	air, bun string, efs embed.FS,
) (ok bool) {

	var group sync.WaitGroup
	//group.Go(func() {
	//	commands.Run(
	//		ctx, failure, info, "app", append(os.Environ(), "DEV=1"), bun,
	//		"x", "vite", "build", "--logLevel=info", "--outDir=dist/client", "--emptyOutDir=true", "--watch",
	//	)
	//})
	//group.Go(func() {
	//	commands.Run(
	//		ctx, failure, info, "app", append(os.Environ(), "DEV=1"), bun,
	//		"x", "vite", "build", "--logLevel=info", "--outDir=dist/server", "--emptyOutDir=true", "--ssr=app.server.ts", "--watch",
	//	)
	//})
	if !files.IsFile(".air.toml") {
		if err := generations.AirConfig(generations.AirConfigOptions{Efs: efs}); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	group.Go(func() { commands.Run(ctx, h, "", append(os.Environ(), "DEV=1"), air) })
	group.Wait()
	ok = true
	return
}
