package sprint

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type MenuOptions struct {
	Title            string
	Items            []MenuItem
	Theme            console.Theme
	Event            events.Event
	RenderHeader     func() string
	RenderTopHint    func() string
	RenderBottomHint func() string
	RenderFooter     func() string
	RenderItem       func(item MenuItem) string
	OnActivate       func(item MenuItem)
	OnDeactivate     func()
	Disabled         bool
	Height           int
}
