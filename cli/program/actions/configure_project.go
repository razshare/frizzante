package actions

import (
	"context"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func ConfigureProject(
	ctx context.Context,
	h *history.Component,
	tags, g, bun, air string,
) (ok bool) {
	if !files.IsFile(bun) && !GenerateBun(h, bun) {
		return
	}
	if !files.IsFile(air) && !GenerateAir(h, air) {
		return
	}
	if !Install(ctx, h, g, bun) {
		return
	}
	if !Package(h, bun) {
		return
	}
	if !Prebuild(ctx, h, tags, g) {
		return
	}
	h.Success("project configured")
	ok = true
	return
}
