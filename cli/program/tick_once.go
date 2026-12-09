package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func TickOnce(key string) {
	if ticked := stores.Get[bool]("tick_once", key); *ticked {
		return
	} else {
		*ticked = true
	}
	Tick()
}
