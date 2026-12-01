package console

import (
	"image/color"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type AppendOptions struct {
	Event events.Event
	Color color.RGBA
	Text  string
}
