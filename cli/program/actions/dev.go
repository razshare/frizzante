package actions

import (
	"context"
	"embed"
	"os"
	"sync"

	"github.com/razshare/frizzante/v2/cli/generations"
	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Dev(
	ctx context.Context,
	failure console.Failure, info console.Info,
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
			failure(err.Error())
			return
		}
	}
	group.Go(func() { commands.Run(ctx, failure, info, "", append(os.Environ(), "DEV=1"), air) })
	group.Wait()
	ok = true
	return
}
