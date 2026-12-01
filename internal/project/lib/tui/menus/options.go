package menus

import (
	"image/color"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type Options struct {
	Id        string
	Event     events.Event
	Color     color.RGBA
	Indicator string
	Items     []string
	OnPick    func(index int, value string)
}
