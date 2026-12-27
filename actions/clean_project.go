package actions

import (
	"context"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func CleanProject(
	c context.Context, h *history.Component,
	g string,
) (ok bool) {
	var err error
	h.Info("cleaning build artifacts...")
	if !commands.Run(c, h, "", os.Environ(), g, "clean") {
		return
	}
	h.Info("removing .gen...")
	if err = os.RemoveAll(".gen"); err != nil {
		h.Failure(err.Error())
		return
	}
	if files.IsDirectory("app") {
		h.Info("removing ./app/dist...")
		if err = os.RemoveAll(filepath.Join("app", "dist")); err != nil {
			h.Failure(err.Error())
			return
		}
		h.Info("removing ./app/.vite...")
		if err = os.RemoveAll(filepath.Join("app", ".vite")); err != nil {
			h.Failure(err.Error())
			return
		}
		h.Info("removing ./app/node_modules...")
		if err = os.RemoveAll(filepath.Join("app", "node_modules")); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	h.Info("removing ./cover.html...")
	if err = os.RemoveAll("cover.html"); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Info("removing ./cover.out...")
	if err = os.RemoveAll("cover.out"); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Success("project cleaned")
	ok = true
	return
}
