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
						current++
						current %= count
					}
				case events.Is(event, keys.ArrowUp...):
					if focused {
						if current--; current < 0 {
							current = count - 1
						}
					}
				}
			} else {
				current = count - 1
			}
			var builder strings.Builder
			builder.WriteString(sprint.Color(theme.Info))
			builder.WriteString(sprint.Bold)
			builder.WriteString(fmt.Sprintf("╭⏱ %s\n", "history"))
			builder.WriteString(sprint.Bleach)
			builder.WriteString(sprint.Color(theme.Info))
			var lines []string
			for _, section := range history.Items {
				if trimmed := strings.TrimSpace(console.Printable(section.Value)); trimmed == "" {
					continue
				}
				lines = append(lines, strings.Split(section.Value, "\n")...)
			}
			var content strings.Builder
			view := views.Component[string](
				current, height,
				&lists.Async[string]{Items: lines},
				func() string { return "" },
				func(count, index int, line string) string {
					content.Reset()
					var indicator string
					if isLineHighlighted := current == index; isLineHighlighted {
						var color colors.RGBA
						if focused {
							color = theme.Info
						} else {
							color = theme.Hint
						}
						indicator = fmt.Sprintf("%s➤%s",
							sprint.Color(color), sprint.Bleach,
						)
					} else {
						indicator = " "
					}
					if isLastLine := index+1 == count; isLastLine {
						content.WriteString(fmt.Sprintf(
							"%s⩩%s%s%s%s\n",
							sprint.Color(theme.Info), indicator, sprint.Bleach, line, sprint.Bleach,
						))
						return content.String()
					}
					content.WriteString(fmt.Sprintf(
						"%s│%s%s%s%s\n",
						sprint.Color(theme.Info), indicator, sprint.Bleach, line, sprint.Bleach,
					))
					return content.String()
				},
				func() string { return "" },
			)
			builder.WriteString(view.Render(event))
			return builder.String()
		},
	}
}
