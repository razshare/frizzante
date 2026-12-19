package actions

import (
	"context"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func ConfigureProject(
	ctx context.Context,
	failure console.Failure, info console.Info, success console.Success,
	tags, g, bun, air string,
) (ok bool) {
	if !files.IsFile(bun) && !GenerateBun(failure, success, bun) {
		return
	}
	if !files.IsFile(air) && !GenerateAir(failure, success, air) {
		return
	}
	if !Install(ctx, failure, info, success, g, bun) {
		return
	}
	if !Package(failure, info, success, bun) {
		return
	}
	if !Prebuild(ctx, failure, info, tags, g) {
		return
	}
	success("project configured")
	ok = true
	return
}
