package console

import (
	"fmt"
	"strings"
	"time"
)

func History(options HistoryOptions) string {
	var builder strings.Builder
	builder.WriteString(ColorText(options.Theme.Info))
	builder.WriteString(Bold)
	builder.WriteString(fmt.Sprintf("┏⏱ %s\n", options.Id))
	builder.WriteString(Bleach)
	builder.WriteString(ColorText(options.Theme.Info))
	const Spacer = " "
	for _, item := range options.Items {
		if trimmed := strings.TrimSpace(Printable(item.Value)); trimmed == "" {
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
				ColorText(options.Theme.Info),
				prefix, Bleach, line,
			))
		}
		builder.WriteString(fmt.Sprintf(
			"%s│ %s ⟡ %s\n",
			ColorText(options.Theme.Info),
			padding, Bleach,
		))
		builder.WriteString(Bleach)
	}
	builder.WriteString(ColorText(options.Theme.Info))
	builder.WriteString("•\n")
	builder.WriteString(Bleach)
	return builder.String()
}
