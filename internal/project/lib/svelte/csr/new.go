//go:build !use_disk

package csr

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func New(opt Options) renders.Render {
	efs := opt.Efs
	var idx = filepath.Join("app", "dist", "client", "index.html")
	idx = strings.ReplaceAll(idx, "\\", "/")
	return func(opt renders.Options) (doc string, err error) {
		if opt.View.RenderMode == views.RenderModeServer {
			return
		}
		var d []byte
		if d, err = efs.ReadFile(idx); err != nil {
			return
		}
		doc = string(d)
		var dd []byte
		if dd, err = json.Marshal(opt.Data); err != nil {
			return "", err
		}
		doc = strings.Replace(doc, "<!--app-head-->", fmt.Sprintf(renders.HeadFormat, ""), 1)
		doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, ""), 1)
		doc = strings.Replace(doc, "<!--app-data-->", fmt.Sprintf(renders.DataFormat, dd), 1)
		return doc, nil
	}
}
