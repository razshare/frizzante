package actions

import (
	"context"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func ConfigureProject(
	c context.Context,
	h *history.Component,
	ts, g, bun, sqlc, air string,
) (ok bool) {
	if files.IsDirectory("app") {
		if !files.IsFile(bun) && !GenerateBun(h, bun) {
			return
		}
	}
	if files.IsFile("queries.sql") || files.IsFile("schema.sql") || files.IsFile("sqlc.yml") {
		if !files.IsFile(sqlc) {
			if !GenerateSqlc(h, sqlc) {
				return
			}
		}
	}
	if !files.IsFile(air) && !GenerateAir(h, air) {
		return
	}
	if !Install(c, h, g, bun) {
		return
	}
	if files.IsDirectory("app") {
		if !Package(c, h, bun) {
			return
		}
	}
	if !Prebuild(c, h, ts, g) {
		return
	}
	h.Success("project configured")
	ok = true
	return
}
