package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type ConfirmOptions struct {
	Title       string
	Theme       console.Theme
	Event       events.Event
	Overflow    bool
	RenderTitle func(val string) string
	RenderValue func(val bool) string
	OnActivate  func(val bool)
}
