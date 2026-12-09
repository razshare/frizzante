package boxes

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func New(options Options) string {
	value := options.Value
	theme := options.Theme
	var borderColor string
	switch options.BorderType {
	case TypeSuccess:
		borderColor = console.ColorText(theme.Success)
	case TypeDanger:
		borderColor = console.ColorText(theme.Danger)
	case TypeWarning:
		borderColor = console.ColorText(theme.Warning)
	case TypeInfo:
		borderColor = console.ColorText(theme.Info)
	case TypeTip:
		borderColor = console.ColorText(theme.Tip)
	case TypePrimary:
		borderColor = console.ColorText(theme.Primary)
	case TypeSecondary:
		borderColor = console.ColorText(theme.Secondary)
	}
	var valueColor string
	switch options.ValueType {
	case TypeSuccess:
		valueColor = console.ColorText(theme.Success)
	case TypeDanger:
		valueColor = console.ColorText(theme.Danger)
	case TypeWarning:
		valueColor = console.ColorText(theme.Warning)
	case TypeInfo:
		valueColor = console.ColorText(theme.Info)
	case TypeTip:
		valueColor = console.ColorText(theme.Tip)
	case TypePrimary:
		valueColor = console.ColorText(theme.Primary)
	case TypeSecondary:
		valueColor = console.ColorText(theme.Secondary)
	}
	var builder strings.Builder
	var width int
	for line := range strings.SplitSeq(value, "\n") {
		var trimmed string
		if trimmed = strings.TrimSpace(line); trimmed == "" {
			continue
		}
		content := strings.TrimSpace(fmt.Sprintf(
			"%s║%s %s %s║%s",
			borderColor, console.Bleach,
			fmt.Sprintf("%s%s%s", valueColor, trimmed, console.Bleach),
			borderColor, console.Bleach,
		))
		if widthLocal := utf8.RuneCountInString(console.Printable(trimmed)); widthLocal > width {
			width = widthLocal
		}
		builder.WriteString(content + "\n")
	}
	body := builder.String()
	builder.Reset()
	builder.WriteString(fmt.Sprintf("%s╔%s", borderColor, console.Bleach))
	builder.WriteString(fmt.Sprintf("%s%s%s", borderColor, strings.Repeat("═", width+2), console.Bleach))
	builder.WriteString(fmt.Sprintf("%s╗%s\n", borderColor, console.Bleach))
	builder.WriteString(body)
	builder.WriteString(fmt.Sprintf("%s╚%s", borderColor, console.Bleach))
	builder.WriteString(fmt.Sprintf("%s%s%s", borderColor, strings.Repeat("═", width+2), console.Bleach))
	builder.WriteString(fmt.Sprintf("%s╝%s", borderColor, console.Bleach))
	builder.WriteString("\n")
	return builder.String()
}
