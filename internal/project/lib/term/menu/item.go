package menu

import "github.com/razshare/frizzante/v2/internal/project/lib/term/draw"

type Item struct {
	draw.ListItem
	OnActivate  func()
	Highlighted bool
	Description string
}
