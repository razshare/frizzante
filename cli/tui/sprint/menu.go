package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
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
	if options.OnHeaderRender == nil {
		options.OnHeaderRender = func() string {
			return fmt.Sprintf(
				"%s%s┌⛶➝ %s%s\n",
				Bold, Color(options.Theme.Secondary), options.Id, Bleach,
			)
		}
	}
	if options.OnItemRender == nil {
		options.OnItemRender = func(item MenuItem) (value string) {
			var indicator string
			if item.Highlighted {
				if options.Disabled {
					indicator = fmt.Sprintf("%s◈%s", Color(options.Theme.UserInput), Bleach)
				} else {
					indicator = fmt.Sprintf("%s◈%s", Color(options.Theme.Primary), Bleach)
				}
			} else {
				indicator = fmt.Sprintf("%s◇%s", Color(options.Theme.UserInput), Bleach)
			}
			var content string
			if options.Disabled {
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.UserInput), item.Value, Bleach)
			} else if item.Highlighted {
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.Primary), item.Value, Bleach)
			} else {
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.UserInput), item.Value, Bleach)
			}
			return fmt.Sprintf(
				"%s│%s %s %s\n",
				Color(options.Theme.Secondary), Bleach, indicator, content,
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
	if options.OnFooterRender == nil {
		options.OnFooterRender = func() string {
			return fmt.Sprintf(
				"%s⩩ %s↑ up • ↓ down • enter submit • esc back%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint), Bleach,
			)
		}
	}
	length := len(options.Items)
	current, setCurrent := stores.Writable[int]("menu", options.Id, "current")
	if !options.Disabled {
		switch true {
		case events.Is(options.Event, keys.Enter):
			for index, item := range options.Items {
				if item.Highlighted = index == current(); !item.Highlighted {
					continue
				}
				options.OnActivate(item)
				break
			}
		case events.Is(options.Event, keys.Escape):
			options.OnDeactivate()
		case events.Is(options.Event, keys.ArrowDown...):
			setCurrent((current() + 1) % length)
		case events.Is(options.Event, keys.ArrowUp...):
			if current() <= 0 {
				setCurrent(length - 1)
			} else {
				setCurrent(current() - 1)
			}
		}
	}
	view := views.Component(
		options.Id,
		current(), options.Height,
		&lists.Async[MenuItem]{Items: options.Items},
		func() string { return options.OnTopHintRender() },
		func(_, index int, item MenuItem) string {
			item.Highlighted = current() == index
			return options.OnItemRender(item)
		},
		func() string { return options.OnBottomHintRender() },
	)
	var builder strings.Builder
	builder.WriteString(options.OnHeaderRender())
	builder.WriteString(view.Render(options.Event))
	builder.WriteString(options.OnFooterRender())
	return Fill(options.Theme, strings.TrimSpace(builder.String()), ".")
}
