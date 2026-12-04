package console

import (
	"strings"
	"unicode/utf8"
)

func Box(value string) string {
	var builder strings.Builder
	var width int
	for line := range strings.SplitSeq(value, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		content := strings.TrimSpace("║ " + trimmed + " ║")
		size := utf8.RuneCountInString(trimmed)
		if size > width {
			width = size
		}
		builder.WriteString(content + "\n")
	}
	body := builder.String()
	builder.Reset()
	builder.WriteString("╔")
	builder.WriteString(strings.Repeat("═", width+2))
	builder.WriteString("╗\n")
	builder.WriteString(body)
	builder.WriteString("╚")
	builder.WriteString(strings.Repeat("═", width+2))
	builder.WriteString("╝\n")
	return builder.String()
}
