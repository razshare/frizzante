package console

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type Next func() (event events.Event, render func(event events.Event))
