package menus

import (
	"fmt"
	"math"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func New(options Options) (value string) {
	size := int(math.Min(float64(len(options.Items)), float64(options.Height+1)))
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
		if options.Height > 0 && index > options.Height {
			break
		}
		if index == *active {
			value += options.OnChange(index, item) + "\n"
			continue
		}
		value += fmt.Sprintf("%d. %s\r\n", index, item)
	}
	return
}
