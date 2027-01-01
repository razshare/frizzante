package send

import (
	"net/http"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

// View sends a view.
func View(
	w http.ResponseWriter,
	req *http.Request,
	rnd renders.Render,
	v views.View,
) (err error) {
	hdr := w.Header()
	if hdr.Get("Location") != "" {
		return
	}
	if strings.Contains(req.Header.Get("Accept"), "application/json") {
		if hdr.Get("Cache-Control") == "" {
			hdr.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		}
		if hdr.Get("Pragma") == "" {
			hdr.Set("Pragma", "no-cache")
		}
		if v.Props == nil {
			v.Props = map[string]string{}
		}
		d := views.NewData(v)
		d.Type = req.Header.Get("X-FrizzanteViewType")
		if err = Json(w, d); err != nil {
			return
		}
		return
	}
	d := views.NewData(v)
	d.Type = req.Header.Get("X-FrizzanteViewType")
	var htm string
	if htm, err = rnd(renders.Options{
		View: v,
		Data: d,
	}); err != nil {
		return
	}
	if hdr.Get("Content-Type") == "" {
		hdr.Set("Content-Type", "text/html")
	}
	_, err = w.Write([]byte(htm))
	return
}
