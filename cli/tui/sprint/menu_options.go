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
	RenderHeader     func(search string) string
	RenderTopHint    func(search string) string
	RenderBottomHint func(search string) string
	RenderFooter     func(search string) string
	RenderItem       func(item MenuItem) string
	OnActivate       func(item MenuItem)
	OnSearch         func(search string)
	OnDeactivate     func()
	Disabled         bool
	Height           int
}
