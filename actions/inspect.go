package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func Inspect(
	c context.Context,
	h *history.Component, i *input.Component,
	ts, g, bun string, itr bool, args ...string,
) (ok bool) {
	var f string
	if f = filepath.Join(".gen", "bin", "s", "metadata.json"); !files.IsFile(f) {
		if !itr {
			h.Failure(fmt.Sprintf("metadata file %s not found", f))
			return
		}
		if !i.Confirm("assemble project?") {
			return
		}
		if !Assemble(c, h, i, ts, g, bun, itr, args...) {
			return
		}
	}
	var d []byte
	var err error
	if d, err = os.ReadFile(f); err != nil {
		h.Failure(err.Error())
		return
	}
	type Metadata struct {
		FileName     string
		LinesCounter int
	}
	var ms map[string]*Metadata
	if err = json.Unmarshal(d, &ms); err != nil {
		h.Failure(err.Error())
		return
	}
	var opts []input.Option
	for key, m := range ms {
		lbl := fmt.Sprintf("%s (%d Lines)", key, m.LinesCounter)
		if c := len(lbl); c > 60 {
			lbl = fmt.Sprintf("...%s", key[c-57:])
		}
		opts = append(opts, input.Option{Value: m.FileName, Label: lbl})
	}
	var fs []string
	if fs = i.MultipleChoice("pick the files you want to open", opts); len(fs) == 0 {
		h.Info("no files selected")
		return
	}
	sfx := " <file.s>"
	var prg string
	if prg = i.TextWithSuffix("provide the program to open the files with", sfx); prg == sfx {
		h.Failure("program name cannot be empty")
		return
	}
	prg = strings.TrimSuffix(prg, sfx)
	for _, f := range fs {
		h.Info(fmt.Sprintf("opening file %s...", f))
		commands.Run(c, h, "", os.Environ(), prg, f)
	}
	h.Success("done")
	ok = true
	return
}
