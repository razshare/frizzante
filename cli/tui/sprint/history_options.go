package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type HistoryOptions struct {
	Id         string
	Event      events.Event
	Dispatcher chan events.Event
	Theme      console.Theme
	Height     int
	Items      []string
}
