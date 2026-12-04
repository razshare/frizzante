package menus

import (
	"image/color"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type Options struct {
	Id            string
	Items         []Item
	Theme         color.RGBA
	Light         color.RGBA
	Event         events.Event
	Activate      func(event events.Event) bool
	OnItemRender  func(item Item) string
	OnTitleRender func(id string) string
	Height        int
}
