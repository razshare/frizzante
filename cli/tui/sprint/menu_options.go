package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type MenuOptions struct {
	Id                 string
	Items              []MenuItem
	Theme              console.Theme
	Event              events.Event
	OnHeaderRender     func() string
	OnTopHintRender    func() string
	OnBottomHintRender func() string
	OnFooterRender     func() string
	OnItemRender       func(item MenuItem) string
	OnActivate         func(item MenuItem)
	OnDeactivate       func()
	Disabled           bool
	Height             int
}
