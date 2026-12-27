package picker

import "github.com/razshare/frizzante/v2/internal/project/lib/term/draw"

type Item struct {
	draw.ListItem
	Highlighted bool
	Selected    bool
}
