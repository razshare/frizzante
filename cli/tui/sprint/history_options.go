package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

type HistoryOptions struct {
	Title        string
	Event        events.Event
	Disabled     bool
	Dispatcher   chan events.Event
	OnDeactivate func()
	Screen       *screens.Screen
	Theme        console.Theme
	Height       int
	Items        []string
}
