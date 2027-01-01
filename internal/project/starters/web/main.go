package main

import (
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/databases/sqlite"
	"github.com/razshare/frizzante/v2/internal/project/lib/routes/fallback"
	"github.com/razshare/frizzante/v2/internal/project/lib/routes/todos"
	"github.com/razshare/frizzante/v2/internal/project/lib/routes/welcome"
	"github.com/razshare/frizzante/v2/internal/project/lib/schema"
	"github.com/razshare/frizzante/v2/internal/project/lib/svelte/ssr"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/guards"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/negotiate"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/routes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/servers"
)

//go:generate frizzante clean
//go:generate frizzante configure
//go:embed app/dist
var efs embed.FS
var erl = log.New(os.Stderr, "[error]: ", log.Ldate|log.Ltime)
var inl = log.New(os.Stdout, "[info]: ", log.Ldate|log.Ltime)
var db, dbe = sqlite.Connect()
var q = schema.New(db)
var rr = ssr.New(ssr.Options{
	Efs:      efs,
	ErrorLog: erl,
	InfoLog:  inl,
	Limit:    1,
})
var gse = guards.Guard{
	Name: "session",
	Handler: func(s scopes.Scope, r *http.Request, w http.ResponseWriter, ok func()) {
		sid, _ := negotiate.SessionId(w, r)
		se, _ := q.FindSessionById(r.Context(), sid)
		if se.ID == "" {
			if err := q.AddSessionWithIdAndRoles(r.Context(), schema.AddSessionWithIdAndRolesParams{
				ID:    sid,
				Roles: "user",
			}); err != nil {
				erl.Printf("error:%v", err)
				return
			}
			se, _ = q.FindSessionById(r.Context(), sid)
		}
		if se.UserID != "guest" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !strings.Contains(se.Roles, "user") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		s[scopes.Session] = se
		ok()
	},
}
var sre = servers.Start(servers.Options{
	ErrorLog: erl,
	InfoLog:  inl,
	Routes: []routes.Route{
		{Pattern: "GET /", Handler: fallback.View(efs)},
		{Pattern: "GET /welcome", Handler: welcome.View(rr)},
		{Pattern: "GET /todos", Handler: todos.View(q, rr), Guards: []guards.Guard{gse}},
		{Pattern: "POST /toggle", Handler: todos.Toggle(q), Guards: []guards.Guard{gse}},
		{Pattern: "POST /add", Handler: todos.Add(q), Guards: []guards.Guard{gse}},
		{Pattern: "POST /remove", Handler: todos.Remove(q), Guards: []guards.Guard{gse}},
	},
})

func main() {
	if err := errors.Join(dbe, sre); err != nil {
		log.Fatal(err)
	}
}
