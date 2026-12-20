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
	efs embed.FS, ignore []string, from, to string,
) (ok bool) {
	if files.IsDirectory(to) {
		if !i.Confirm(fmt.Sprintf("%s already exists. Remove?", to)) {
			h.Failure(fmt.Sprintf("%s already exists", to))
			return
		}
		if err := os.RemoveAll(to); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if embeds.IsDirectory(efs, from) {
		var err error
		var entries []string
		if entries, err = embeds.ReadDirectory(efs, from); err != nil {
			h.Failure(err.Error())
			return
		}
		for _, entry := range entries {
			if os.Getenv("DEBUG") == "1" {
				h.Info(fmt.Sprintf("embedded file: %s", entry))
			}
			var ignored bool
			for _, fileName := range ignore {
				if ignored = strings.HasPrefix(entry, fileName); ignored {
					break
				}
			}
			if ignored {
				continue
			}
			name := filepath.Join(
				to, strings.ReplaceAll(
					strings.TrimPrefix(entry, from),
					"/",
					string(filepath.Separator),
				),
			)
			if err = embeds.CopyFile(efs, entry, name); err != nil {
				return
			}
		}
	} else if embeds.IsFile(efs, from) {
		if err := embeds.CopyFile(efs, from, to); err != nil {
			h.Failure(err.Error())
			return
		}
	} else {
		h.Failure(fmt.Sprintf("%s not found", from))
		return
	}
	h.Success(fmt.Sprintf("%s created", to))
	ok = true
	return
}
