package menu

import "github.com/razshare/frizzante/v2/tui/draw"

type Item struct {
	draw.ListItem
	OnActivate func()
}
