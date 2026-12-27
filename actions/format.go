package actions

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Format(c context.Context, h *history.Component, g, bun string) (ok bool) {
	if !commands.Run(c, h, "", os.Environ(), g, "fmt", "./...") {
		h.Failure("could not format go code")
		return
	}
	if files.IsDirectory("app") {
		if !commands.Run(c, h, "app", os.Environ(), bun, "x", "prettier", "--write", ".") {
			h.Failure("could not format js code")
			return
		}
	}
	h.Success("project formatted")
	ok = true
	return
}
