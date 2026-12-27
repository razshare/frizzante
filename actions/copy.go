package actions

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/embeds"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func Copy(
	h *history.Component, i *input.Component,
	efs embed.FS, ign []string, f, t string,
	intr bool,
) (ok bool) {
	if files.IsDirectory(t) || files.IsFile(t) {
		if !intr {
			h.Failure(fmt.Sprintf("%s already exists", t))
			return
		}
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", t)) {
			h.Failure(fmt.Sprintf("%s already exists", t))
			return
		}
		if err := os.RemoveAll(t); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if embeds.IsDirectory(efs, f) {
		var err error
		var its []string
		if its, err = embeds.ReadDirectory(efs, f); err != nil {
			h.Failure(err.Error())
			return
		}
		for _, it := range its {
			if os.Getenv("DEBUG") == "1" {
				h.Info(fmt.Sprintf("embedded file: %s", it))
			}
			var ignLoc bool
			for _, floc := range ign {
				if ignLoc = strings.HasPrefix(it, floc); ignLoc {
					break
				}
			}
			if ignLoc {
				continue
			}
			nm := filepath.Join(
				t,
				strings.ReplaceAll(
					strings.TrimPrefix(it, f),
					"/",
					string(filepath.Separator),
				),
			)
			if err = embeds.CopyFile(efs, it, nm); err != nil {
				h.Failure(err.Error())
				return
			}
		}
	} else if embeds.IsFile(efs, f) {
		if err := embeds.CopyFile(efs, f, t); err != nil {
			h.Failure(err.Error())
			return
		}
	} else {
		h.Failure(fmt.Sprintf("%s not found", f))
		return
	}
	h.Success(fmt.Sprintf("%s created", t))
	ok = true
	return
}
