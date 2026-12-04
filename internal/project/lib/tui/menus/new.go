package menus

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func New(options Options) string {
	if options.Height <= 0 {
		options.Height = 5
	}
	if options.Activate == nil {
		options.Activate = func(event events.Event) bool {
			return events.IsSpaceBar(event)
		}
	}
	if options.OnTitleRender == nil {
		options.OnTitleRender = func(title string) string {
			return fmt.Sprintf(
				"%s%s⮻ %s %s",
				console.Bold, console.Color(options.Light), options.Id, console.Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item Item) (value string) {
			if item.Highlighted {
				//return fmt.Sprintf(
				//	"%s│%s %s▣ %s%s",
				//	console.Color(options.Light), console.Bleach,
				//	console.Color(options.Theme), item.Value, console.Bleach,
				//)
				return fmt.Sprintf(
					"%s│%s %s» %s%s",
					console.Color(options.Light), console.Bleach,
					console.Color(options.Theme), item.Value, console.Bleach,
				)
			}
			//return fmt.Sprintf(
			//	"%s│%s □ %s",
			//	console.Color(options.Light), console.Bleach, item.Value,
			//)
			return fmt.Sprintf(
				"%s│%s   %s",
				console.Color(options.Light), console.Bleach, item.Value,
			)
		}
	}
	size := int(math.Min(float64(len(options.Items)), float64(options.Height+1)))
	highlighted := stores.Get[int](options.Id, "highlighted")
	switch true {
	case options.Activate(options.Event):
		for index, item := range options.Items {
			if item.Highlighted = index == *highlighted; !item.Highlighted {
				continue
			}
			item.OnActive()
			options.Event.Ticker.Reset(time.Nanosecond)
		}
	case events.IsKey(options.Event, keys.ArrowDown...):
		*highlighted++
		*highlighted %= size
	case events.IsKey(options.Event, keys.ArrowUp...):
		if *highlighted <= 0 {
			*highlighted = size - 1
		} else {
			*highlighted--
		}
	}
	var builder strings.Builder
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString("\n")
	for index, item := range options.Items {
		if options.Height > 0 && index > options.Height {
			break
		}
		item.Highlighted = item.Id == *highlighted
		builder.WriteString(options.OnItemRender(item))
		builder.WriteString("\n")
	}
	return builder.String()
}
