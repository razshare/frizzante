package menus

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/text"
)

func New(options Options) (value string) {
	size := len(options.Items)
	active := stores.Get[int](options.Id, "active")
	if events.IsEnter(options.Event) {
		options.OnPick(*active, options.Items[*active])
	}
	if events.IsKey(options.Event, keys.ArrowDown...) {
		*active++
		*active %= size
	}
	if events.IsKey(options.Event, keys.ArrowUp...) {
		if *active <= 0 {
			*active = size - 1
		} else {
			*active--
		}
	}
	for index, item := range options.Items {
		if index == *active {
			value += text.WithForeground(options.Color, fmt.Sprintf("%s %d. %s\r\n", options.Indicator, index, item))
			continue
		}
		value += fmt.Sprintf("%d. %s\r\n", index, item)
	}
	return
}
