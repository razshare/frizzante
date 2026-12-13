package histories

import (
	"fmt"
	colors "image/color"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
	"github.com/razshare/frizzante/v2/cli/tui/views"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

func Component(
	dispatcher chan events.Event,
	history *History,
	theme console.Theme,
	height int,
) components.Component {
	return components.Component{
		Render: func(event events.Event) string {
			var count int
			if count = len(history.Items); count == 0 {
				return ""
			}
			type Item struct {
				Height int
				Lines  []string
			}
			type ItemLine struct {
				Item  *Item
				Value string
			}
			var items []Item
			var itemsLines []ItemLine
			var countItemsLines int
			for _, section := range history.Items {
				if trimmed := strings.TrimSpace(sprint.Printable(section.Value)); trimmed == "" {
					continue
				}
				var item Item
				for line := range strings.SplitSeq(section.Value, "\n") {
					item.Height++
					countItemsLines++
					itemsLines = append(itemsLines, ItemLine{
						Item:  &item,
						Value: line,
					})
				}
				items = append(items, item)
			}
			current, setCurrent := console.Store[int]("history", "current")
			defer func() { setCurrent(current) }()
			focused, setFocused := console.Store[bool]("history", "focused")
			if focused {
				switch true {
				case events.Is(event, keys.Escape),
					events.Is(event, keys.Enter):
					focused = false
					setFocused(focused)
					defer func() { go events.Tick(dispatcher) }()
				case events.Is(event, keys.ArrowDown...):
					if focused {
						value := itemsLines[current].Item.Height
						current += value
						current %= countItemsLines
					}
				case events.Is(event, keys.ArrowUp...):
					if focused {
						value := itemsLines[current].Item.Height
						if current -= value; current < 0 {
							current = countItemsLines - 1
						}
					}
				}
			} else {
				value := itemsLines[current].Item.Height
				current = countItemsLines - value
			}
			var builder strings.Builder
			builder.WriteString(sprint.Color(theme.Info))
			builder.WriteString(sprint.Bold)
			builder.WriteString(fmt.Sprintf("╭⏱ %s\n", "history"))
			builder.WriteString(sprint.Bleach)
			builder.WriteString(sprint.Color(theme.Info))
			var content strings.Builder
			view := views.Component[ItemLine](
				current, height,
				&lists.Async[ItemLine]{Items: itemsLines},
				func() string { return "" },
				func(count, index int, line ItemLine) string {
					content.Reset()
					var indicator string
					if isLineHighlighted := current == index; isLineHighlighted {
						var color colors.RGBA
						if focused {
							color = theme.Info
						} else {
							color = theme.Hint
						}
						indicator = fmt.Sprintf(
							"%s➤%s",
							sprint.Color(color), sprint.Bleach,
						)
					} else {
						indicator = " "
					}
					if isLastItem := index+1 == count; isLastItem {
						content.WriteString(fmt.Sprintf(
							"%s⩩%s%s%s%s\n",
							sprint.Color(theme.Info), indicator, sprint.Bleach, line.Value, sprint.Bleach,
						))
						return content.String()
					}
					content.WriteString(fmt.Sprintf(
						"%s│%s%s%s%s\n",
						sprint.Color(theme.Info), indicator, sprint.Bleach, line.Value, sprint.Bleach,
					))
					return content.String()
				},
				func() string { return "" },
			)
			builder.WriteString(view.Render(event))
			return sprint.Fill(theme, strings.TrimSpace(builder.String()), ".")
		},
	}
}
