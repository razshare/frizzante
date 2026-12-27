package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/tags"
)

func BuildMigrate(
	c context.Context,
	h *history.Component,
	ts, g, out string,
) (ok bool) {
	if !files.IsDirectory("migrate") {
		ok = true
		return
	}
	var err error
	var fs []string
	if fs, err = files.FindWithSuffix("migrate", ".go"); err != nil {
		h.Failure(err.Error())
		return
	}
	if len(fs) == 0 {
		return
	}
	bout := filepath.Join(strings.ReplaceAll(out, "/", string(filepath.Separator)), "migrate")
	bts := make([]string, 0)
	if len(ts) > 0 {
		var pts []string
		if pts, err = tags.Parse(ts); err != nil {
			return
		}
		tsl := make([]string, 0)
		for _, pt := range pts {
			tsl = append(tsl, pt)
		}
		bts = append(bts, fmt.Sprintf("-tags=%s", strings.Join(tsl, ",")))
	}
	bargs := []string{"build", fmt.Sprintf("-o=%s", bout)}
	bargs = append(bargs, bts...)
	bargs = append(bargs, fmt.Sprintf(".%smigrate", string(filepath.Separator)))
	if !commands.Run(c, h, "", os.Environ(), g, bargs...) {
		h.Failure("something went wrong while building migrate")
		return
	}
	h.Success(fmt.Sprintf("project migrate built into %s", bout))
	ok = true
	return
}
