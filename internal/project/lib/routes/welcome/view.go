package welcome

import (
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/send"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func View(rr renders.Render) routes.Handler {
	return func(_ scopes.Scope, r *http.Request, w http.ResponseWriter) {
		_ = send.View(w, r, rr, views.View{
			Name: "Welcome",
		})
	}
}
