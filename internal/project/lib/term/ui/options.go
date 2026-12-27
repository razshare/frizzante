package ui

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

type Options struct {
	Ticker      events.Ticker
	Code        stores.Store[int]
	Interactive bool
}
