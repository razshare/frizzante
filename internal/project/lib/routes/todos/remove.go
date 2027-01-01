package todos

import (
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/receive"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
)

func Remove(q *schema.Queries) routes.Handler {
	return func(s scopes.Scope, r *http.Request, w http.ResponseWriter) {
		var it struct {
			Id string `form:"id"`
		}
		c := r.Context()
		se := s[scopes.Session].(schema.Session)
		_ = receive.Form(r, &it)
		_ = q.RemoveTodosByIdAndSessionId(c, schema.RemoveTodosByIdAndSessionIdParams{
			ID:        it.Id,
			SessionID: se.ID,
		})
		_ = q.ModifySessionById(r.Context(), schema.ModifySessionByIdParams{
			ID:    se.ID,
			Error: se.Error,
		})
		w.Header().Set("Location", "/todos")
		w.WriteHeader(302)
	}
}
