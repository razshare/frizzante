package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/files"
	"github.com/razshare/frizzante/v2/tags"
	"github.com/razshare/frizzante/v2/tui/commands"
	"github.com/razshare/frizzante/v2/tui/history"
)

func Migrate(
	c context.Context,
	h *history.Component,
	ts, g string, args ...string,
) (ok bool) {
	if !files.IsDirectory("migrate") {
		return
	}
	var err error
	var fs []string
	if fs, err = files.ReadDirectory("migrate"); err != nil {
		h.Failure(err.Error())
		return
	}
	for _, f := range fs {
		if strings.HasSuffix(f, ".go") {
			margs := []string{"run"}
			if len(ts) > 0 {
				var pts []string
				if pts, err = tags.Parse(ts); err != nil {
					return
				}
				tsl := make([]string, 0)
				for _, pt := range pts {
					tsl = append(tsl, pt)
				}
				margs = append(margs, fmt.Sprintf("-tags=%s", strings.Join(tsl, ",")))
			}
			margs = append(margs, fmt.Sprintf(".%smigrate", string(filepath.Separator)))
			margs = append(margs, args...)
			if !commands.Run(c, h, "", os.Environ(), g, margs...) {
				h.Failure("something went wrong while running migrations")
				return
			}
			h.Success("database migrated")
			break
		}
	}
	ok = true
	return
}
