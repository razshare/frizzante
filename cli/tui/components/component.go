package components

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type Component struct {
	Id      string
	Mode    ComponentMode
	OnMount func()
	Render  func(event events.Event) string
}
