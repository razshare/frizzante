package history

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"

type Options struct {
	Id    string
	Theme themes.Theme
	Items []Item
}
