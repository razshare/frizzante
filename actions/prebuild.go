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

func Prebuild(
	c context.Context,
	h *history.Component,
	ts, g string,
	args ...string,
) (ok bool) {
	if !files.IsDirectory("pre") {
		ok = true
		return
	}
	var err error
	var fs []string
	if fs, err = files.FindWithSuffix("pre", ".go"); err != nil {
		h.Failure(err.Error())
		return
	}
	if len(fs) == 0 {
		return
	}
	bargs := []string{"run"}
	if len(ts) > 0 {
		var pts []string
		if pts, err = tags.Parse(ts); err != nil {
			h.Failure(err.Error())
			return
		}
		tsl := make([]string, 0)
		for _, pt := range pts {
			tsl = append(tsl, pt)
		}
		bargs = append(bargs, fmt.Sprintf("-tags=%s", strings.Join(tsl, ",")))
	}
	bargs = append(bargs, fmt.Sprintf(".%spre", string(filepath.Separator)))
	bargs = append(bargs, args...)
	if !commands.Run(c, h, "", os.Environ(), g, bargs...) {
		h.Failure("something went wrong while running prebuild")
		return
	}
	ok = true
	return
}
