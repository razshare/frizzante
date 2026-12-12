package components

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type Component struct {
	Mode   ComponentMode
	Render func(event events.Event) string
}
