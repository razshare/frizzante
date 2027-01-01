package todos

import (
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/receive"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
)

func Toggle(q *schema.Queries) routes.Handler {
	return func(s scopes.Scope, r *http.Request, w http.ResponseWriter) {
		var it struct {
			Id    string `form:"id"`
			Value int64  `form:"value"`
		}
		c := r.Context()
		session := s[scopes.Session].(schema.Session)
		_ = receive.Form(r, &it)
		_ = q.ToggleTodosByIdAndSessionId(c, schema.ToggleTodosByIdAndSessionIdParams{
			ID:        it.Id,
			SessionID: session.ID,
			Checked:   it.Value,
		})
		_ = q.ModifySessionById(c, schema.ModifySessionByIdParams{
			ID:    session.ID,
			Error: session.Error,
		})
		w.Header().Set("Location", "/todos")
		w.WriteHeader(302)
	}
}
