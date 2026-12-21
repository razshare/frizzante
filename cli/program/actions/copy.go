package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/cli/tui/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/embeds"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Copy(
	hst *history.Component, inp *input.Component,
	efs embed.FS, ign []string, frm, to string,
	intr bool,
) (ok bool) {
	if files.IsDirectory(to) {
		if !intr {
			hst.Failure(fmt.Sprintf("%s already exists", to))
			return
		}
		if !inp.Confirm(fmt.Sprintf("%s already exists. Remove?", to)) {
			hst.Failure(fmt.Sprintf("%s already exists", to))
			return
		}
		if err := os.RemoveAll(to); err != nil {
			hst.Failure(err.Error())
			return
		}
	}
	if embeds.IsDirectory(efs, frm) {
		var err error
		var entries []string
		if entries, err = embeds.ReadDirectory(efs, frm); err != nil {
			hst.Failure(err.Error())
			return
		}
		for _, entry := range entries {
			if os.Getenv("DEBUG") == "1" {
				hst.Info(fmt.Sprintf("embedded file: %s", entry))
			}
			var ignored bool
			for _, fileName := range ign {
				if ignored = strings.HasPrefix(entry, fileName); ignored {
					break
				}
			}
			if ignored {
				continue
			}
			name := filepath.Join(
				to, strings.ReplaceAll(
					strings.TrimPrefix(entry, frm),
					"/",
					string(filepath.Separator),
				),
			)
			if err = embeds.CopyFile(efs, entry, name); err != nil {
				return
			}
		}
	} else if embeds.IsFile(efs, frm) {
		if err := embeds.CopyFile(efs, frm, to); err != nil {
			hst.Failure(err.Error())
			return
		}
	} else {
		hst.Failure(fmt.Sprintf("%s not found", frm))
		return
	}
	hst.Success(fmt.Sprintf("%s created", to))
	ok = true
	return
}
