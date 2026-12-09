package history

import (
	"fmt"
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func New(options Options) string {
	var builder strings.Builder
	builder.WriteString(console.ColorText(options.Theme.Info))
	builder.WriteString(console.Bold)
	builder.WriteString(fmt.Sprintf("┏⏱ %s\n", options.Id))
	builder.WriteString(console.Bleach)
	builder.WriteString(console.ColorText(options.Theme.Info))
	const Spacer = " "
	for _, item := range options.Items {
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
				console.ColorText(options.Theme.Info),
				prefix, console.Bleach, line,
			))
		}
		builder.WriteString(fmt.Sprintf(
			"%s│ %s ⟡ %s\n",
			console.ColorText(options.Theme.Info),
			padding, console.Bleach,
		))
		builder.WriteString(console.Bleach)
	}
	builder.WriteString(console.ColorText(options.Theme.Info))
	builder.WriteString("•\n")
	builder.WriteString(console.Bleach)
	return builder.String()
}
