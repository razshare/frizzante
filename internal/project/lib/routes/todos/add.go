package todos

import (
	"net/http"
	"uuid"

	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/receive"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
)

func Add(q *schema.Queries) routes.Handler {
	return func(s scopes.Scope, r *http.Request, w http.ResponseWriter) {
		var it struct {
			Description string `form:"description"`
		}
		c := r.Context()
		se := s[scopes.Session].(schema.Session)
		_ = receive.Form(r, &it)
		if it.Description == "" {
			se.Error = "description cannot be empty"
			return
		}
		_ = q.AddTodoWithIdAndSessionId(c, schema.AddTodoWithIdAndSessionIdParams{
			ID:          uuid.New().String(),
			SessionID:   se.ID,
			Description: it.Description,
		})
		_ = q.ModifySessionById(r.Context(), schema.ModifySessionByIdParams{
			ID:    se.ID,
			Error: se.Error,
		})
		w.Header().Set("Location", "/todos")
		w.WriteHeader(302)
	}
}
