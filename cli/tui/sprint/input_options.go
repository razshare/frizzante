package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type InputOptions struct {
	Id          string
	Theme       console.Theme
	Event       events.Event
	RenderTitle func(title string) string
	RenderValue func(value string) string
	OnActivate  func(value string)
}
