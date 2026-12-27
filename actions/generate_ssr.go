package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateSsr(
	h *history.Component, i *input.Component,
	efs embed.FS, intr bool,
) (ok bool) {
	var err error
	dir := filepath.Join("lib", "ssr")
	if files.IsDirectory(dir) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", dir))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", dir)) {
			h.Failure("cannot continue generating ssr package because it already exists")
			return
		}
		if err = os.RemoveAll(dir); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !Copy(h, i, efs, make([]string, 0), "internal/project/lib/ssr", filepath.Join("lib", "ssr"), intr) {
		return
	}
	if !FixImports(h, filepath.Join("lib", "ssr")) {
		return
	}
	ok = true
	return
}
