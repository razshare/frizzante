package actions

import (
	"embed"
	"fmt"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateTermMakefile(
	h *history.Component, i *input.Component,
	efs embed.FS, intr bool,
) (ok bool) {
	f := "makefile"
	if files.IsFile(f) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", f))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", f)) {
			h.Info("cannot continue generating make file because it already exists")
			return
		}
		var err error
		if err = os.RemoveAll(f); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !Copy(h, i, efs, make([]string, 0), fmt.Sprintf("internal/project/starters/term/%s", f), f, intr) {
		return
	}
	ok = true
	return
}
