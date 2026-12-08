package menus

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

type Options struct {
	Id                 string
	Items              []Item
	Theme              themes.Theme
	Event              events.Event
	Ticker             *time.Ticker
	OnTitleRender      func(id string) string
	OnTopHintRender    func() string
	OnBottomHintRender func() string
	OnItemRender       func(item Item) string
	OnActivate         func(item Item)
	OnDeactivate       func()
	Height             int
}
