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
	h *history.Component, i *input.Component,
	efs embed.FS, ign []string, f, t string,
	intr bool,
) (ok bool) {
	if files.IsDirectory(t) {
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
		var entries []string
		if entries, err = embeds.ReadDirectory(efs, f); err != nil {
			h.Failure(err.Error())
			return
		}
		for _, entry := range entries {
			if os.Getenv("DEBUG") == "1" {
				h.Info(fmt.Sprintf("embedded file: %s", entry))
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
				t, strings.ReplaceAll(
					strings.TrimPrefix(entry, f),
					"/",
					string(filepath.Separator),
				),
			)
			if err = embeds.CopyFile(efs, entry, name); err != nil {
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
