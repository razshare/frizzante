package sprint

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type MenuOptions struct {
	Id                 string
	Items              []MenuItem
	Theme              console.Theme
	Event              events.Event
	OnTitleRender      func(id string) string
	OnTopHintRender    func() string
	OnBottomHintRender func() string
	OnItemRender       func(item MenuItem) string
	OnActivate         func(item MenuItem)
	OnDeactivate       func()
	Height             int
}
