//go:build !use_disk

package send

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/embeds"
	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/mime"
)

// RequestedFile sends the file requested by the http.
//
// Returns false if connection is websockets, server sent events
// or the file was not found.
func RequestedFile(w http.ResponseWriter, r *http.Request, efs embed.FS, dir string) (x bool, err error) {
	uri := strings.TrimPrefix(strings.ReplaceAll(filepath.Join(dir, r.RequestURI), "/", string(filepath.Separator)), "/")
	efn := strings.Join([]string{"app", "dist", "client", uri}, "/")
	if embeds.IsFile(efs, efn) {
		var f fs.File
		if f, err = efs.Open(efn); err != nil {
			return
		}
		var inf os.FileInfo
		if inf, err = f.Stat(); err != nil {
			return
		}
		hdr := w.Header()
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", mime.Parse(efn))
		}
		if w.Header().Get("Content-Length") == "" {
			hdr.Set("Content-Length", fmt.Sprintf("%d", inf.Size()))
		}
		buf := make([]byte, inf.Size())
		if _, err = f.Read(buf); err != nil {
			return
		}
		http.ServeContent(w, r, efn, inf.ModTime(), bytes.NewReader(buf))
		x = true
		return
	}
	fn := filepath.Join("app", "dist", "client", strings.ReplaceAll(uri, "/", string(filepath.Separator)))
	if files.IsFile(fn) {
		hdr := w.Header()
		if w.Header().Get("Content-Type") == "" {
			hdr.Set("Content-Type", mime.Parse(fn))
		}
		http.ServeFile(w, r, fn)
		x = true
		return
	}
	return
}
