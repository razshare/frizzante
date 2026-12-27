package actions

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
)

func GenerateSnapshot(
	h *history.Component, i *input.Component,
	url string, intr bool,
) (ok bool) {
	if url == "" {
		if !intr {
			h.Failure("statics url is empty")
			return
		}
		if url = i.Text("statics url"); url == "" {
			h.Failure("statics url is empty")
			return
		}
	}
	dir := filepath.Join(".gen", "snapshot")
	cli := http.Client{}
	var err error
	var sreq *http.Request
	if sreq, err = http.NewRequest("GET", url, nil); err != nil {
		h.Failure(err.Error())
		return
	}
	sreq.Header.Add("Accept", "application/json")
	var sres *http.Response
	if sres, err = cli.Do(sreq); err != nil {
		h.Failure(err.Error())
		return
	}
	if sres.Body != nil {
		defer func() {
			if cerr := sres.Body.Close(); cerr != nil {
				h.Failure(cerr.Error())
				ok = false
			}
		}()
	}
	var sdat []byte
	if sdat, err = io.ReadAll(sres.Body); err != nil {
		h.Failure(err.Error())
		return
	}
	var spth []string
	if err = json.Unmarshal(sdat, &spth); err != nil {
		h.Failure(err.Error())
		return
	}
	if err = os.RemoveAll(dir); err != nil {
		h.Failure(err.Error())
		return
	}
	gen := func(url string) (err error) {
		var pth string
		if chk := strings.SplitN(strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://"), "/", 2); len(chk) >= 2 {
			pth = strings.ReplaceAll(chk[1], "/", string(filepath.Separator))
		}
		if err = os.MkdirAll(filepath.Join(dir, pth), os.ModePerm); err != nil {
			return
		}
		var req *http.Request
		if req, err = http.NewRequest("GET", url, nil); err != nil {
			return
		}
		req.Header.Add("Accept", "text/html")
		req.Header.Add("X-FrizzanteViewType", "snapshot")
		var res *http.Response
		if res, err = cli.Do(req); err != nil {
			return
		}
		if res.Body != nil {
			defer func() {
				if cerr := res.Body.Close(); cerr != nil {
					if err == nil {
						err = cerr
					}
				}
			}()
		}
		var d []byte
		if d, err = io.ReadAll(res.Body); err != nil {
			return
		}
		f := filepath.Join(dir, pth, "index.html")
		if err = os.WriteFile(f, d, os.ModePerm); err != nil {
			return
		}
		if req, err = http.NewRequest("GET", url, nil); err != nil {
			return
		}
		req.Header.Add("Accept", "application/json")
		req.Header.Add("X-FrizzanteViewType", "snapshot")
		var jsn *http.Response
		if jsn, err = cli.Do(req); err != nil {
			return
		}
		if jsn.Body != nil {
			defer func() {
				if cerr := jsn.Body.Close(); cerr != nil {
					if err == nil {
						err = cerr
					}
				}
			}()
		}
		var djsn []byte
		if djsn, err = io.ReadAll(jsn.Body); err != nil {
			return
		}
		fjsn := filepath.Join(dir, pth, "data.json")
		if err = os.WriteFile(fjsn, djsn, os.ModePerm); err != nil {
			return
		}
		return
	}
	var pths string
	if pts := strings.SplitN(strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://"), "/", 2); len(pts) >= 2 {
		pths = "/" + pts[1]
	}
	for _, pth := range spth {
		if pth == pths {
			h.Info(fmt.Sprintf("skipping %s because it matches the statics path", pth))
			continue
		}
		loc := fmt.Sprintf("http://127.0.0.1:8080%s", pth)
		if err = gen(loc); err != nil {
			if pths == "/favicon.ico" {
				h.Warning("could not snapshot /favicon.ico")
				continue
			}
			return
		}
		h.Success(fmt.Sprintf("content generated from %s", loc))
	}
	if err = files.CopyDirectory(filepath.Join("app", "dist", "client", "assets"), filepath.Join(dir, "assets")); err != nil {
		h.Failure(err.Error())
		return
	}
	ok = true
	return
}
