package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type HistoryOptions struct {
	Title        string
	Event        events.Event
	Disabled     bool
	Pointer      string
	OnDeactivate func()
	Theme        console.Theme
	Height       int
	Items        []string
}
