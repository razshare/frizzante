//go:build use_disk

package send

import (
	"embed"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/mime"
)

// RequestedFile sends the file requested by the http.
//
// Returns false if connection is websockets, server sent events
// or the file was not found.
func RequestedFile(w http.ResponseWriter, r *http.Request, _ embed.FS, dir string) (x bool, err error) {
	uri := strings.TrimPrefix(strings.ReplaceAll(filepath.Join(dir, r.RequestURI), "/", string(filepath.Separator)), "/")
	fn := filepath.Join("app", "dist", "client", uri)
	if files.IsFile(fn) {
		x = true
		hdr := w.Header()
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", mime.Parse(fn))
		}
		http.ServeFile(w, r, fn)
		return
	}
	return
}
