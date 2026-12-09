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
				"%s%s┏⩩ %s %s",
				console.Bold, console.ColorText(options.Theme.Secondary), options.Id, console.Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item Item) (value string) {
			if item.Current {
				return fmt.Sprintf(
					"%s│%s %s● %s%s",
					console.ColorText(options.Theme.Secondary), console.Bleach,
					console.ColorText(options.Theme.Primary), item.Value, console.Bleach,
				)
			}
			return fmt.Sprintf(
				"%s│%s ○ %s%s%s",
				console.ColorText(options.Theme.Secondary), console.Bleach,
				console.ColorText(options.Theme.UserInput), item.Value, console.Bleach,
			)
		}
	}
	if options.OnTopHintRender == nil {
		options.OnTopHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				console.ColorText(options.Theme.Secondary),
				console.ColorText(options.Theme.Hint),
				console.Bleach,
			)
		}
	}
	if options.OnBottomHintRender == nil {
		options.OnBottomHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				console.ColorText(options.Theme.Secondary),
				console.ColorText(options.Theme.Hint),
				console.Bleach,
			)
		}
	}
	length := len(options.Items)
	current := stores.Get[int]("menu", options.Id, "current")
	switch true {
	case events.Match(options.Event, keys.Enter):
		for index, item := range options.Items {
			if item.Current = index == *current; !item.Current {
				continue
			}
			options.OnActivate(item)
			break
		}
	case events.Match(options.Event, keys.Escape):
		options.OnDeactivate()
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
	view := views.Align(views.AlignOptions[Item]{
		Height:  options.Height,
		Items:   options.Items,
		Current: *current,
	})
	var builder strings.Builder
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString("\n")
	if view.PositionStart > 0 {
		builder.WriteString(options.OnTopHintRender())
	}
	for index, item := range view.ItemsVisible {
		item.Current = view.PositionStart+index == view.PositionCurrent
		builder.WriteString(options.OnItemRender(item))
		builder.WriteString("\n")
	}
	if view.PositionEnd < length {
		builder.WriteString(options.OnBottomHintRender())
	}
	builder.WriteString(fmt.Sprintf(
		"%s• %s↑ up • ↓ down • enter submit • esc back%s\n",
		console.ColorText(options.Theme.Secondary),
		console.ColorText(options.Theme.Hint), console.Bleach,
	))
	return builder.String()
}
