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
	if options.OnSearch == nil {
		options.OnSearch = func(_ string) {
			// Noop.
		}
	}
	if options.RenderHeader == nil {
		options.RenderHeader = func(search string) string {
			return fmt.Sprintf(
				"%s%s┌⛶➝ %s %s⁋/> %s%s%s\n",
				Bold, Color(options.Theme.Secondary), options.Title,
				Color(options.Theme.Hint), Color(options.Theme.UserInput), search, Bleach,
			)
		}
	}
	if options.RenderItem == nil {
		options.RenderItem = func(item MenuItem) (value string) {
			var indicator string
			if item.RenderValue == nil {
				item.RenderValue = func() string { return "" }
			}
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
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.UserInput), item.RenderValue(), Bleach)
			} else if item.Highlighted {
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.Primary), item.RenderValue(), Bleach)
			} else {
				content = fmt.Sprintf("%s%s%s", Color(options.Theme.UserInput), item.RenderValue(), Bleach)
			}
			return fmt.Sprintf(
				"%s│%s %s %s\n",
				Color(options.Theme.Secondary), Bleach, indicator, content,
			)
		}
	}
	if options.RenderTopHint == nil {
		options.RenderTopHint = func(_ string) string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
			)
		}
	}
	if options.RenderBottomHint == nil {
		options.RenderBottomHint = func(_ string) string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
			)
		}
	}
	if options.RenderFooter == nil {
		options.RenderFooter = func(_ string) string {
			return fmt.Sprintf(
				"%s⩩ %s↑ up • ↓ down • enter submit • esc back%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint), Bleach,
			)
		}
	}
	items := options.Items
	height := options.Height
	position, setPosition := stores.Value[int](fmt.Sprintf("menu/%s/current", options.Title))
	search, setSearch := stores.Value[string](fmt.Sprintf("menu/%s/search", options.Title))
	if !options.Disabled {
		switch true {
		case events.Is(options.Event, keys.Enter):
			for index, item := range items {
				if item.Highlighted = index == position(); !item.Highlighted {
					continue
				}
				setSearch("")
				options.OnSearch(search())
				go options.OnActivate(item)
				break
			}
		case events.Is(options.Event, keys.Escape):
			go options.OnDeactivate()
		case events.Is(options.Event, keys.ArrowDown...):
			setPosition((position() + 1) % len(items))
		case events.Is(options.Event, keys.ArrowUp...):
			if position() <= 0 {
				setPosition(len(items) - 1)
			} else {
				setPosition(position() - 1)
			}
		case events.Is(options.Event, keys.Backspace):
			if count := len(search()); count > 0 {
				setSearch(search()[:count-1])
				options.OnSearch(search())
			}
		case events.Is(options.Event, keys.CtrlBackspace):
			if count := len(search()); count > 0 {
				var cutoff int
				for index := count - 1; index >= 0; index-- {
					if character := search()[index]; character == ' ' {
						cutoff = index
						break
					}

				}
				setSearch(search()[:cutoff])
				options.OnSearch(search())
			}
		default:
			if content := Printable(string(options.Event.Data)); content != "" {
				setSearch(search() + content)
				options.OnSearch(search())
			}
		}
	}
	if count := len(items); count > 0 {
		setPosition(position() % len(items))
	} else {
		setPosition(0)
	}
	view := views.Component(
		options.Title,
		position(), height,
		&lists.Async[MenuItem]{Items: items},
		func() string { return options.RenderTopHint(search()) },
		func(_, index int, item MenuItem) string {
			item.Highlighted = position() == index
			return options.RenderItem(item)
		},
		func() string { return options.RenderBottomHint(search()) },
	)
	var builder strings.Builder
	builder.WriteString(options.RenderHeader(search()))
	builder.WriteString(view.Render(options.Event))
	builder.WriteString(options.RenderFooter(search()))
	return Fill(options.Theme, strings.TrimSpace(builder.String()), ".")
}
