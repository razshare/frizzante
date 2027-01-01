package fallback

import (
	"embed"
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/send"
)

func View(efs embed.FS) routes.Handler {
	return func(s scopes.Scope, r *http.Request, w http.ResponseWriter) {
		if x, _ := send.RequestedFile(w, r, efs, "/"); !x {
			send.ToLocation(w, "/welcome")
		}
	}
}
