package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type InputOptions struct {
	Id            string
	Theme         console.Theme
	Event         events.Event
	OnTitleRender func(title string) string
	OnValueRender func(value string) string
	OnActivate    func(value string)
	OnDeactivate  func()
}
