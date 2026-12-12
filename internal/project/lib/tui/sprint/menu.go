package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/views"
)

func Menu(options MenuOptions) string {
	if options.Height <= 0 {
		options.Height = 5
	}
	if options.OnActivate == nil {
		options.OnActivate = func(item MenuItem) {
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
				Bold, Color(options.Theme.Secondary), options.Id, Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item MenuItem) (value string) {
			if item.Current {
				return fmt.Sprintf(
					"%s│%s %s● %s%s",
					Color(options.Theme.Secondary), Bleach,
					Color(options.Theme.Primary), item.Value, Bleach,
				)
			}
			return fmt.Sprintf(
				"%s│%s ○ %s%s%s",
				Color(options.Theme.Secondary), Bleach,
				Color(options.Theme.UserInput), item.Value, Bleach,
			)
		}
	}
	if options.OnTopHintRender == nil {
		options.OnTopHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
			)
		}
	}
	if options.OnBottomHintRender == nil {
		options.OnBottomHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
			)
		}
	}
	length := len(options.Items)
	current, setCurrent := console.Store[int]("menu", options.Id, "current")
	defer func() { setCurrent(current) }()
	switch true {
	case events.Is(options.Event, console.Enter):
		for index, item := range options.Items {
			if item.Current = index == current; !item.Current {
				continue
			}
			options.OnActivate(item)
			break
		}
	case events.Is(options.Event, console.Escape):
		options.OnDeactivate()
	case events.Is(options.Event, console.ArrowDown...):
		current++
		current %= length
	case events.Is(options.Event, console.ArrowUp...):
		if current <= 0 {
			current = length - 1
		} else {
			current--
		}
	}
	view := views.New(views.ViewOptions[MenuItem]{
		Height:  options.Height,
		Items:   options.Items,
		Current: current,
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
		Color(options.Theme.Secondary),
		Color(options.Theme.Hint), Bleach,
	))
	return builder.String()
}
