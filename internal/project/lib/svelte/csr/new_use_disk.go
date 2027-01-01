//go:build use_disk

package csr

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func New(_ Options) renders.Render {
	var idx = filepath.Join("app", "dist", "client", "index.html")
	var doc string
	doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, ""), 1)
	doc = strings.Replace(doc, "<!--app-head-->", fmt.Sprintf(renders.HeadFormat, ""), 1)
	idx = strings.ReplaceAll(idx, "/", string(filepath.Separator))
	idx = strings.ReplaceAll(idx, "\\", string(filepath.Separator))
	return func(opt renders.Options) (doc string, err error) {
		if opt.View.RenderMode == views.RenderModeServer {
			return
		}
		var d []byte
		if d, err = os.ReadFile(idx); err != nil {
			return
		}
		var dd []byte
		if dd, err = json.Marshal(opt.Data); err != nil {
			return
		}
		doc = strings.Replace(string(d), "<!--app-head-->", fmt.Sprintf(renders.HeadFormat, ""), 1)
		doc = strings.Replace(doc, "<!--app-body-->", fmt.Sprintf(renders.BodyFormat, ""), 1)
		doc = strings.Replace(doc, "<!--app-data-->", fmt.Sprintf(renders.DataFormat, dd), 1)
		return doc, nil
	}
}
