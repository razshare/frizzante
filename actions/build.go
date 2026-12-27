package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/tags"
)

func Build(
	c context.Context,
	h *history.Component,
	ts, g, bun, out string, args ...string,
) (ok bool) {
	if !Prebuild(c, h, ts, g, args...) {
		return
	}
	if !Package(c, h, bun) {
		return
	}
	bout := filepath.Join(strings.ReplaceAll(out, "/", string(filepath.Separator)), "start")
	bts := make([]string, 0)
	if len(ts) > 0 {
		var err error
		var pts []string
		if pts, err = tags.Parse(ts); err != nil {
			h.Failure(err.Error())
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
	bargs = append(bargs, ".")
	if !commands.Run(c, h, "", os.Environ(), g, bargs...) {
		h.Failure("something went wrong while building start\"")
		return
	}
	h.Success(fmt.Sprintf("start binary built into %s", bout))
	if !BuildMigrate(c, h, ts, g, out) {
		return
	}
	if !Postbuild(c, h, ts, g, args...) {
		return
	}
	ok = true
	return
}
