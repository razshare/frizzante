package actions

import (
	"context"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/cli/tui/commands"
	"github.com/razshare/frizzante/v2/cli/tui/history"
)

func CleanProject(
	ctx context.Context, hst *history.Component,
	g string,
) (ok bool) {
	var err error
	hst.Info("cleaning build artifacts...")
	if !commands.Run(ctx, hst, "", os.Environ(), g, "clean") {
		return
	}
	hst.Info("removing .gen...")
	if err = os.RemoveAll(".gen"); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Info("removing ./app/dist...")
	if err = os.RemoveAll(filepath.Join("app", "dist")); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Info("removing ./app/.vite...")
	if err = os.RemoveAll(filepath.Join("app", ".vite")); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Info("removing ./app/node_modules...")
	if err = os.RemoveAll(filepath.Join("app", "node_modules")); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Info("removing ./cover.html...")
	if err = os.RemoveAll("cover.html"); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Info("removing ./cover.out...")
	if err = os.RemoveAll("cover.out"); err != nil {
		hst.Failure(err.Error())
		return
	}
	hst.Success("project cleaned")
	ok = true
	return
}
