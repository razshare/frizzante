package hestory

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func New(options Options) string {
	var builder strings.Builder
	builder.WriteString(console.Color(options.Theme.Info))
	builder.WriteString(console.Bold)
	builder.WriteString(fmt.Sprintf("┏⏱ %s\n", options.Id))
	builder.WriteString(console.Bleach)
	builder.WriteString(console.Color(options.Theme.Info))
	for _, item := range options.Items {
		if trimmed := strings.TrimSpace(console.Printable(item.Value)); trimmed == "" {
			continue
		}
		builder.WriteString(fmt.Sprintf(
			"%s┊ %d:%d:%d ➜ %s%s\n",
			console.Color(options.Theme.Info),
			item.CreatedAt.Hour(),
			item.CreatedAt.Minute(),
			item.CreatedAt.Second(),
			console.Bleach,
			item.Value,
		))
		builder.WriteString(console.Bleach)
	}
	builder.WriteString(console.Bleach)
	return builder.String()
}
