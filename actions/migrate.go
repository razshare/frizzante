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
	"github.com/razshare/frizzante/v2/platforms"
	"github.com/razshare/frizzante/v2/tags"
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
	if fs, err = files.ReadDirectoryRecursively("migrate"); err != nil {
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
			env := os.Environ()
			if p := platforms.Detect(); p == platforms.WindowsAmd64 || p == platforms.WindowsArm64 {
				env = append(env, "CGO_ENABLED=1")
			}
			if !commands.Run(c, h, "", env, g, margs...) {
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
