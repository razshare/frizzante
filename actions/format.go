package actions

import (
	"context"
	"os"
	"os/exec"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Format(c context.Context, h *history.Component, g, sqlc, bun string) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "fmt", "./...") {
		h.Failure("could not format go code")
		return
	}
	var xbun bool
	var xsqlc bool
	if _, err := exec.LookPath(bun); err == nil {
		xbun = true
	} else {
		h.Info("bun binary not found, skipping formatting")
	}
	if _, err := exec.LookPath(sqlc); err == nil {
		xsqlc = true
	} else {
		h.Info("sqlc binary not found, skipping formatting")
	}
	if xbun && files.IsDirectory("app") {
		if !commands.Run(c, h, "app", os.Environ(), bun, "x", "prettier", "--write", ".") {
			h.Failure("could not format js code")
			return
		}
	}
	if xsqlc {
		if !commands.Run(c, h, "", os.Environ(), sqlc, "fmt") {
			h.Failure("could not format sql code")
			return
		}
	}
	h.Success("project formatted")
	ok = true
	return
}
