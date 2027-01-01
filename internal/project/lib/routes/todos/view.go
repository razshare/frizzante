package todos

import (
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/send"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/views/renders"
)

func View(q *schema.Queries, rr renders.Render) routes.Handler {
	return func(s scopes.Scope, r *http.Request, w http.ResponseWriter) {
		c := r.Context()
		se := s[scopes.Session].(schema.Session)
		td, _ := q.FindTodosBySessionId(c, se.ID)
		_ = q.ModifySessionById(c, schema.ModifySessionByIdParams{
			ID: se.ID,
		})
		_ = send.View(w, r, rr, views.View{
			Name: "Todos",
			Props: Props{
				Error: se.Error,
				Items: td,
			},
		})
	}

}
