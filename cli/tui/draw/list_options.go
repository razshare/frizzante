package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
)

type ListOptions struct {
	Items            []ListItem
	Theme            console.Theme
	RenderHeader     func() string
	RenderTopHint    func() string
	RenderBottomHint func() string
	RenderFooter     func() string
	RenderItem       func(it ListItem) string
	Width            int
	Height           int
}
