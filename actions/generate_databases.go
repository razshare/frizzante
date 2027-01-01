package actions

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateDatabases(
	c context.Context,
	h *history.Component, i *input.Component,
	g string, efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("lib", "databases")
	if files.IsDirectory(dir) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", dir))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			h.Failure("cannot continue generating databases package because it already exists")
			return
		}
		if err = os.RemoveAll(dir); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/lib/databases", filepath.Join("lib", "databases"), intr) {
		return
	}
	if !FixImports(h, filepath.Join("lib", "databases")) {
		return
	}
	if !InstallGo(c, h, g) {
		return
	}
	ok = true
	return
}
