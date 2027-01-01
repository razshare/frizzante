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

func GenerateSvelteCsr(
	c context.Context,
	h *history.Component, i *input.Component,
	g string, efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("lib", "svelte", "csr")
	if files.IsDirectory(dir) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", dir))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			h.Failure("cannot continue generating svelte csr package because it already exists")
			return
		}
		if err = os.RemoveAll(dir); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/lib/svelte/csr", filepath.Join("lib", "svelte", "csr"), intr) {
		return
	}
	if !FixImports(h, filepath.Join("lib", "svelte", "csr")) {
		return
	}
	if !InstallGo(c, h, g) {
		return
	}
	ok = true
	return
}
