package menus

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/views"
)

func New(options Options) string {
	if options.Height <= 0 {
		options.Height = 5
	}
	if options.OnActivate == nil {
		options.OnActivate = func(item Item) {
			// Noop.
		}
	}
	if options.OnDeactivate == nil {
		options.OnDeactivate = func() {
			// Noop.
		}
	}
	if options.OnTitleRender == nil {
		options.OnTitleRender = func(title string) string {
			return fmt.Sprintf(
				"%s%s⩩ %s %s",
				console.Bold, console.Color(options.Theme.Secondary), options.Id, console.Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item Item) (value string) {
			if item.Current {
				return fmt.Sprintf(
					"%s│%s %s● %s%s",
					console.Color(options.Theme.Secondary), console.Bleach,
					console.Color(options.Theme.Primary), item.Value, console.Bleach,
				)
			}
			return fmt.Sprintf(
				"%s│%s ○ %s%s%s",
				console.Color(options.Theme.Secondary), console.Bleach,
				console.Color(options.Theme.UserInput), item.Value, console.Bleach,
			)
		}
	}
	if options.OnTopHintRender == nil {
		options.OnTopHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				console.Color(options.Theme.Secondary),
				console.Color(options.Theme.Hint),
				console.Bleach,
			)
		}
	}
	if options.OnBottomHintRender == nil {
		options.OnBottomHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				console.Color(options.Theme.Secondary),
				console.Color(options.Theme.Hint),
				console.Bleach,
			)
		}
	}
	length := len(options.Items)
	current := stores.Get[int](options.Id, "current")
	switch true {
	case events.Match(options.Event, keys.Enter):
		for index, item := range options.Items {
			if item.Current = index == *current; !item.Current {
				continue
			}
			options.OnActivate(item)
			options.Event.Ticker.Reset(1)
			break
		}
	case events.Match(options.Event, keys.Escape):
		options.OnDeactivate()
		options.Event.Ticker.Reset(1)
	case events.Match(options.Event, keys.ArrowDown...):
		*current++
		*current %= length
	case events.Match(options.Event, keys.ArrowUp...):
		if *current <= 0 {
			*current = length - 1
		} else {
			*current--
		}
	}
	view := views.Center(views.CenterOptions[Item]{
		Id: options.Id,
		View: views.View[Item]{
			Height:  options.Height,
			Items:   options.Items,
			Current: *current,
		},
	})
	var builder strings.Builder
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString("\n")
	if view.Start > 0 {
		builder.WriteString(options.OnTopHintRender())
	}
	for index, item := range view.Visible {
		item.Current = view.Start+index == view.Current
		builder.WriteString(options.OnItemRender(item))
		builder.WriteString("\n")
	}
	if view.End < length {
		builder.WriteString(options.OnBottomHintRender())
	}
	return builder.String()
}
