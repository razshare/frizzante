package actions

import (
	"context"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/files"
	"github.com/razshare/frizzante/v2/tui/history"
)

func ConfigureProject(
	c context.Context,
	h *history.Component,
	ts, g, bun, air string,
) (ok bool) {
	if !files.IsFile(bun) && !GenerateBun(h, bun) {
		return
	}
	if !files.IsFile(air) && !GenerateAir(h, air) {
		return
	}
	if !Install(c, h, g, bun) {
		return
	}
	if !Package(h, bun) {
		return
	}
	if !Prebuild(c, h, ts, g) {
		return
	}
	h.Success("project configured")
	ok = true
	return
}
