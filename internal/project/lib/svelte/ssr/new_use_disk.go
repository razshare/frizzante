//go:build use_disk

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

	"github.com/evanw/esbuild/pkg/api"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/svelte/ssr/esbuild"
	"github.com/razshare/frizzante/v2/internal/project/lib/svelte/ssr/javascript"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func New(opt Options) renders.Render {
	erl := opt.ErrorLog
	inl := opt.InfoLog
	if erl == nil {
		erl = log.New(os.Stderr, "[error]: ", log.Ldate|log.Ltime)
	}
	if inl == nil {
		inl = log.New(os.Stdout, "[info]: ", log.Ldate|log.Ltime)
	}
	var srv = filepath.Join("app", "dist", "server", "app.server.js")
	var idx = filepath.Join("app", "dist", "client", "index.html")
	srv = strings.ReplaceAll(srv, "/", string(filepath.Separator))
	srv = strings.ReplaceAll(srv, "\\", string(filepath.Separator))
	idx = strings.ReplaceAll(idx, "/", string(filepath.Separator))
	idx = strings.ReplaceAll(idx, "\\", string(filepath.Separator))
	var gor = func(opt renders.Options) (jsr javascript.Render, err error) {
		if !files.IsFile(srv) {
			err = fmt.Errorf("file %s not found", srv)
			return
		}
		emp := fmt.Sprintf(".%s%s", string(os.PathSeparator), filepath.Join(".gen", "empty.ts"))
		jsr, err = javascript.NewRender(javascript.NewRenderOptions{
			Server:   srv,
			InfoLog:  inl,
			ErrorLog: erl,
			FindSource: func() (src string, err error) {
				var srvd []byte
				if srvd, err = os.ReadFile(srv); err != nil {
					return
				}
				if !files.IsFile(emp) {
					if err = os.WriteFile(emp, []byte("export default {}"), os.ModePerm); err != nil {
						return
					}
				}
				// currently Svelte imports `node:crypto` and `node:async_hooks`, which will break our runtime,
				// so we need to strip them off from the bundle.
				// see issues #17762 and #17771:
				// https://github.com/sveltejs/svelte/issues/17762
				// https://github.com/sveltejs/svelte/issues/17771
				src = strings.Replace(string(srvd), `await obfuscated_import(`, "await import(", 1)
				if src, err = esbuild.Bundle("app", api.FormatCommonJS, src, map[string]string{
					"node:crypto":      strings.ReplaceAll(emp, string(os.PathSeparator), "/"),
					"node:async_hooks": strings.ReplaceAll(emp, string(os.PathSeparator), "/"),
				}); err != nil {
					return
				}
				return
			},
		})
		return
	}
	return func(opt renders.Options) (doc string, err error) {
		if !files.IsFile(idx) {
			err = fmt.Errorf("file %s not found", idx)
			return
		}
		var d []byte
		if d, err = os.ReadFile(idx); err != nil {
			return
		}
		doc = string(d)
		v := opt.View
		if v.RenderMode == views.RenderModeServer || v.RenderMode == views.RenderModeFull {
			var jsr javascript.Render
			if jsr, err = gor(opt); err != nil {
				return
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
			var data []byte
			if data, err = json.Marshal(opt.Data); err != nil {
				return
			}
			doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, ""), 1)
			doc = strings.Replace(doc, "<!--app-head-->", fmt.Sprintf(renders.HeadFormat, ""), 1)
			doc = strings.Replace(doc, "<!--app-data-->", fmt.Sprintf(renders.DataFormat, data), 1)
			return
		}
		err = errors.New("unknown render mode")
		return
	}
}
