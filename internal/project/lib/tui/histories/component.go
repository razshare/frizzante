package histories

import (
	"fmt"
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/libraries"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/sprint"
)

func Component(history *History, theme console.Theme) libraries.Component {
	return libraries.Component{
		Render: func(event events.Event) string {
			if len(history.Items) == 0 {
				return ""
			}
			var builder strings.Builder
			builder.WriteString(sprint.Color(theme.Info))
			builder.WriteString(sprint.Bold)
			builder.WriteString(fmt.Sprintf("┏⏱ %s\n", "history"))
			builder.WriteString(sprint.Bleach)
			builder.WriteString(sprint.Color(theme.Info))
			const Spacer = " "
			for _, item := range history.Items {
				if trimmed := strings.TrimSpace(console.Printable(item.Value)); trimmed == "" {
					continue
				}
				dateTime := item.CreatedAt.Format(time.TimeOnly)
				padding := strings.Repeat(Spacer, len(dateTime))
				var counter int
				for line := range strings.SplitSeq(item.Value, "\n") {
					counter++
					var prefix string
					if counter == 1 {
						prefix = dateTime
					} else {
						prefix = padding
					}
					builder.WriteString(fmt.Sprintf(
						"%s│ %s │ %s%s\n",
						sprint.Color(theme.Info),
						prefix, sprint.Bleach, line,
					))
				}
				builder.WriteString(fmt.Sprintf(
					"%s│ %s ⟡ %s\n",
					sprint.Color(theme.Info),
					padding, sprint.Bleach,
				))
				builder.WriteString(sprint.Bleach)
			}
			builder.WriteString(sprint.Color(theme.Info))
			builder.WriteString("•\n")
			builder.WriteString(sprint.Bleach)
			return builder.String()
		},
	}
}
