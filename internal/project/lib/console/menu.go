package console

import (
	"fmt"
	"strings"
)

func New(options MenuOptions) string {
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
				Bold, ColorText(options.Theme.Secondary), options.Id, Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item MenuItem) (value string) {
			if item.Current {
				return fmt.Sprintf(
					"%s│%s %s● %s%s",
					ColorText(options.Theme.Secondary), Bleach,
					ColorText(options.Theme.Primary), item.Value, Bleach,
				)
			}
			return fmt.Sprintf(
				"%s│%s ○ %s%s%s",
				ColorText(options.Theme.Secondary), Bleach,
				ColorText(options.Theme.UserInput), item.Value, Bleach,
			)
		}
	}
	if options.OnTopHintRender == nil {
		options.OnTopHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				ColorText(options.Theme.Secondary),
				ColorText(options.Theme.Hint),
				Bleach,
			)
		}
	}
	if options.OnBottomHintRender == nil {
		options.OnBottomHintRender = func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				ColorText(options.Theme.Secondary),
				ColorText(options.Theme.Hint),
				Bleach,
			)
		}
	}
	length := len(options.Items)
	current := StoreGet[int]("menu", options.Id, "current")
	switch true {
	case AppEventIs(options.Event, Enter):
		for index, item := range options.Items {
			if item.Current = index == *current; !item.Current {
				continue
			}
			options.OnActivate(item)
			break
		}
	case AppEventIs(options.Event, Escape):
		options.OnDeactivate()
	case AppEventIs(options.Event, ArrowDown...):
		*current++
		*current %= length
	case AppEventIs(options.Event, ArrowUp...):
		if *current <= 0 {
			*current = length - 1
		} else {
			*current--
		}
	}
	view := ViewAlign(ViewAlignOptions[MenuItem]{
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
		ColorText(options.Theme.Secondary),
		ColorText(options.Theme.Hint), Bleach,
	))
	return builder.String()
}
