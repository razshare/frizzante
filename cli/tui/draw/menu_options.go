package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

type MenuOptions struct {
	Title            string
	Search           string
	Items            []MenuItem
	Theme            console.Theme
	Position         int
	RenderHeader     func(val string) string
	RenderTopHint    func(val string) string
	RenderBottomHint func(val string) string
	RenderFooter     func(val string) string
	RenderItem       func(it MenuItem, act bool) string
	Previous         stores.Store[windows.Window[MenuItem]]
	Disabled         bool
	Height           int
}
