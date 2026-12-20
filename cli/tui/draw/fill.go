package draw

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func Fill(theme console.Theme, content string, filler string) string {
	type Line struct {
		Width int
		Value string
	}
	var width int
	var lines []Line
	for value := range strings.SplitSeq(content, "\n") {
		line := Line{Width: utf8.RuneCountInString(text.Printable(value)), Value: value}
		width = max(width, line.Width)
		lines = append(lines, line)
	}
	var builder strings.Builder
	for _, line := range lines {
		delta := width - line.Width
		builder.WriteString(line.Value)
		if delta > 0 {
			builder.WriteString(Color(theme.Hint))
			builder.WriteString(strings.Repeat(filler, delta))
			builder.WriteString(Bleach)
		}
		builder.WriteString("\n")
	}
	return builder.String()
}
