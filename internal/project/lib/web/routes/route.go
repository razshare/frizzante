package routes

import "github.com/razshare/frizzante/v2/internal/project/lib/web/guards"

type Route struct {
	Pattern string
	Handler Handler
	Guards  []guards.Guard
}
