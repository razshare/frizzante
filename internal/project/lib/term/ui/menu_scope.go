package ui

import (
	"context"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

type MenuScope struct {
	Interactive bool
	Ticker      events.Ticker
	Code        stores.Store[int]
	Focus       stores.Store[string]
	Command     stores.Store[string]
	Context     stores.Store[context.Context]
	Cancel      func()
}
