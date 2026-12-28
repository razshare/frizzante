package ui

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

type MenuScope struct {
	Interactive bool
	Ticker      events.Ticker
	Code        stores.Store[int]
	Focus       stores.Store[string]
	Command     stores.Store[string]
}
