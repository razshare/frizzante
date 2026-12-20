package components

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type Component struct {
	Id      string
	Mode    Mode
	OnMount func()
	Exclude func() bool
	Update  func(ev events.Event)
	Draw    func(event events.Event) string
}
