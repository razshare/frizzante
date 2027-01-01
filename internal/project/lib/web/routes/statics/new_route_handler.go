package statics

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/send"
)

// NewRouteHandler creates a route handler that lists all static routes of a given server.
func NewRouteHandler(its []routes.Route) routes.Handler {
	return func(_ scopes.Scope, r *http.Request, w http.ResponseWriter) {
		if acc := r.Header.Get("Accept"); acc != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "only application/json can be produced; requested %s", acc)
			return
		}
		stt := make([]string, 0)
		for _, it := range its {
			if pts := strings.SplitN(it.Pattern, " ", 2); len(pts) >= 2 && pts[0] == "GET" {
				stt = append(stt, pts[1])
			}
		}
		stt = append(stt, "/favicon.ico")
		_ = send.Json(w, stt)
	}
}
