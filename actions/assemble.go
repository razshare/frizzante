package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/extensions"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/security"
)

func Assemble(
	c context.Context,
	h *history.Component, i *input.Component,
	ts, g, bun string, itr bool, args ...string,
) (ok bool) {
	xt := extensions.Find()
	var err error
	if !Build(c, h, ts, g, bun, filepath.Join(".gen", "bin"), args...) {
		return
	}
	if fn := filepath.Join(".gen", "bin", "s"); files.IsDirectory(fn) {
		if err = os.RemoveAll(fn); err != nil {
			h.Failure(err.Error())
			return
		}
	}
	type Metadata struct {
		FileName     string
		LinesCounter int
	}
	its := make(map[string]*os.File)
	var ms = make(map[string]*Metadata)
	var it *os.File
	var m *Metadata
	var wrt = func(msg string) {
		const Text = "TEXT "
		if strings.HasPrefix(msg, Text) {
			hdr, _ := strings.CutPrefix(msg, Text)
			hdr = strings.ReplaceAll(hdr, "(", "")
			hdr = strings.ReplaceAll(hdr, ")", "")
			hdr = strings.TrimSpace(hdr)
			pts := strings.SplitN(hdr, " ", 2)
			var key string
			var id string
			var f string
			var c int
			if c = len(pts); c < 2 {
				key = "unknown.s"
				id = "unknown.s"
				f = filepath.Join(".gen", "bin", "s", "unknown.s")
			} else {
				key = pts[1]
				id = security.Sha1(key)
				if f, err = filepath.Abs(filepath.Join(".gen", "bin", "s", id+".s")); err != nil {
					h.Failure(err.Error())
					return
				}
			}
			var x bool
			if m, x = ms[key]; !x {
				m = &Metadata{FileName: f}
				ms[key] = m
			}
			if !files.IsFile(f) {
				if err = os.MkdirAll(filepath.Dir(f), os.ModePerm); err != nil {
					h.Failure(err.Error())
					return
				}
				if it, err = os.Create(f); err != nil {
					h.Failure(err.Error())
					return
				}
				its[f] = it
			} else {
				it = its[f]
			}
		}
		if it == nil {
			return
		}
		m.LinesCounter++
		if _, err = it.WriteString(msg); err != nil {
			h.Failure(err.Error())
			return
		}
		if _, err = it.WriteString("\n"); err != nil {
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
	h.Info("assembling code into files...")
	if !commands.Run(
		c, hh, "", os.Environ(),
		g, "tool", "objdump", "-S", filepath.Join(".gen", "bin", "start"+xt),
	) {
		return
	}
	h.Info("closing file handlers...")
	for _, it := range its {
		if err = it.Close(); err != nil {
			h.Failure(err.Error())
		}
	}
	var d []byte
	h.Info("marshalling ids...")
	if d, err = json.MarshalIndent(ms, "", " "); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Info("creating metadata.json...")
	if err = os.WriteFile(filepath.Join(".gen", "bin", "s", "metadata.json"), d, os.ModePerm); err != nil {
		h.Failure(err.Error())
		return
	}
	h.Success(fmt.Sprintf("assembly project created at %s", filepath.Join(".gen", "bin", "s")))
	ok = true
	return
}
