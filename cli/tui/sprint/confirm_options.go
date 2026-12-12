package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type ConfirmOptions struct {
	Id            string
	Theme         console.Theme
	Event         events.Event
	AllowOverflow bool
	OnTitleRender func(title string) string
	OnValueRender func(value bool) string
	OnActivate    func(value bool)
	OnDeactivate  func()
}
