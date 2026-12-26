package components

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type Component struct {
	Id      string
	Mode    Mode
	OnMount func()
	Ignore  func() bool
	Update  func(ev events.Event)
	Render  func(ev events.Event) string
}
