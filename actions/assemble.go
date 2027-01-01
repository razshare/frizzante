package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razshare/frizzante/v2/extensions"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func Assemble(
	c context.Context,
	h *history.Component, i *input.Component,
	ts, g, bun string, itr bool, args ...string,
) (ok bool) {
	xt := extensions.Find()
	var err error
	var fn string
	if fn = filepath.Join(".gen", "bin", "start.s"); files.IsFile(fn) {
		if !itr {
			h.Failure(fmt.Sprintf("assembly file %s already exists", fn))
			return
		}
		if !i.Confirm("assembly file already exists. Remove?") {
			h.Failure(fmt.Sprintf("could not assemble project because an assembly file %s already exists", fn))
			return
		}
		if err = os.RemoveAll(fn); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	if !Build(c, h, ts, g, bun, filepath.Join(".gen", "bin"), args...) {
		return
	}
	var f *os.File
	if f, err = os.Create(fn); err != nil {
		h.Failure(err.Error())
		return
	}
	var wrt = func(msg string) {
		if _, err := f.WriteString(msg); err != nil {
			h.Failure(err.Error())
			return
		}
		if _, err := f.WriteString("\n"); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	hh := &history.Component{
		Info:    console.Info(wrt),
		Failure: console.Failure(wrt),
		Warning: console.Warning(wrt),
		Success: console.Success(wrt),
		Tip:     console.Tip(wrt),
	}
	h.Info(fmt.Sprintf("dumping assembly code into %s...", fn))
	if !commands.Run(c, hh, "", os.Environ(), g, "tool", "objdump", "-S", filepath.Join(".gen", "bin", "start"+xt)) {
		return
	}
	h.Success(fmt.Sprintf("project assembled at %s", fn))
	ok = true
	return
}
