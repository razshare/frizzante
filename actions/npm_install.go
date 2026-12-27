package actions

import (
	"context"
	"fmt"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func NpmInstall(
	c context.Context,
	h *history.Component,
	bun string, pkgs ...string,
) (ok bool) {
	if len(pkgs) == 0 {
		h.Info("no packages to add")
		return
	}
	if !files.IsDirectory("app") {
		h.Failure("app directory not found")
		return
	}
	var n int
	for _, pkg := range pkgs {
		h.Info(fmt.Sprintf("adding %s", pkg))
		if !commands.Run(c, h, "app", os.Environ(), bun, "add", "-D", pkg) {
			h.Failure(fmt.Sprintf("failed to add package %s", pkg))
			return
		}
		h.Success(fmt.Sprintf("added %s packages to app/node_modules", pkg))
		n++
	}
	if n > 0 {
		h.Success(fmt.Sprintf("successfully installed %d package(s) to app/node_modules", n))
	}
	ok = true
	return
}
