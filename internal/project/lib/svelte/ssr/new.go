//go:build !use_disk

package ssr

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/embeds"
	"github.com/razshare/frizzante/v2/internal/project/lib/svelte/ssr/javascript"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func New(opt Options) renders.Render {
	efs := opt.Efs
	lmt := opt.Limit
	erl := opt.ErrorLog
	inl := opt.InfoLog
	if erl == nil {
		erl = log.New(os.Stderr, "[error]: ", log.Ldate|log.Ltime)
	}
	if inl == nil {
		inl = log.New(os.Stdout, "[info]: ", log.Ldate|log.Ltime)
	}
	if lmt < 0 {
		inl.Printf("ssr limit is set to %d, which is not allowed; defaulting to 1", lmt)
		lmt = 1
	}
	var mut sync.Mutex
	var srv = filepath.Join("app", "dist", "server", "app.server.js")
	var idx = filepath.Join("app", "dist", "client", "index.html")
	var jsrc = make(chan javascript.Render, 1)
	srv = strings.ReplaceAll(srv, "\\", "/")
	idx = strings.ReplaceAll(idx, "\\", "/")
	var gor = func(opt renders.Options) (jsr javascript.Render, err error) {
		if !embeds.IsFile(efs, srv) {
			err = fmt.Errorf("file %s not found", srv)
			return
		}
		var d []byte
		if d, err = efs.ReadFile(srv); err != nil {
			return
		}
		src := string(d)
		jsr, err = javascript.NewRender(javascript.NewRenderOptions{
			Server:     srv,
			InfoLog:    inl,
			ErrorLog:   erl,
			FindSource: func() (string, error) { return src, nil },
		})
		return
	}
	return func(opt renders.Options) (doc string, err error) {
		if !embeds.IsFile(efs, idx) {
			err = fmt.Errorf("file %s not found", idx)
			return
		}
		var d []byte
		if d, err = efs.ReadFile(idx); err != nil {
			return
		}
		doc = string(d)
		v := opt.View
		if v.RenderMode == views.RenderModeServer || v.RenderMode == views.RenderModeFull {
			var jsr javascript.Render
			if lmt >= 0 {
				mut.Lock()
				if lmt >= 0 {
					lmt--
				}
				mut.Unlock()
				if jsr, err = gor(opt); err != nil {
					mut.Lock()
					lmt++
					mut.Unlock()
					return
				}
				defer func() { go func() { jsrc <- jsr }() }()
			} else {
				jsr = <-jsrc
				defer func() { go func() { jsrc <- jsr }() }()
			}
			var hd string
			var bod string
			if hd, bod, err = jsr(javascript.RenderOptions{View: v}); err != nil {
				return
			}
			if v.RenderMode == views.RenderModeServer {
				doc = renders.NoScript.ReplaceAllString(doc, "")
			}
			if v.RenderMode == views.RenderModeServer {
				doc = strings.Replace(doc, "<!--app-data-->", "", 1)
			} else {
				var dd []byte
				if dd, err = json.Marshal(opt.Data); err != nil {
					return
				}
				doc = strings.Replace(doc, "<!--app-data-->", fmt.Sprintf(renders.DataFormat, dd), 1)
			}
			doc = strings.Replace(doc, "<!--app-head-->", hd, 1)
			doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, bod), 1)
			return
		}

		if v.RenderMode == views.RenderModeClient {
			var d []byte
			if d, err = json.Marshal(opt.Data); err != nil {
				return
			}
			doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, ""), 1)
			doc = strings.Replace(doc, "<!--app-head-->", fmt.Sprintf(renders.HeadFormat, ""), 1)
			doc = strings.Replace(doc, "<!--app-data-->", fmt.Sprintf(renders.DataFormat, d), 1)
			return
		}
		err = errors.New("unknown render mode")
		return
	}
}
