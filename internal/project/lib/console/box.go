package console

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func Box(options BoxOptions) string {
	value := options.Value
	theme := options.Theme
	var borderColor string
	switch options.BorderType {
	case BoxTypeSuccess:
		borderColor = ColorText(theme.Success)
	case BoxTypeDanger:
		borderColor = ColorText(theme.Danger)
	case BoxTypeWarning:
		borderColor = ColorText(theme.Warning)
	case BoxTypeInfo:
		borderColor = ColorText(theme.Info)
	case BoxTypeTip:
		borderColor = ColorText(theme.Tip)
	case BoxTypePrimary:
		borderColor = ColorText(theme.Primary)
	case BoxTypeSecondary:
		borderColor = ColorText(theme.Secondary)
	}
	var valueColor string
	switch options.ValueType {
	case BoxTypeSuccess:
		valueColor = ColorText(theme.Success)
	case BoxTypeDanger:
		valueColor = ColorText(theme.Danger)
	case BoxTypeWarning:
		valueColor = ColorText(theme.Warning)
	case BoxTypeInfo:
		valueColor = ColorText(theme.Info)
	case BoxTypeTip:
		valueColor = ColorText(theme.Tip)
	case BoxTypePrimary:
		valueColor = ColorText(theme.Primary)
	case BoxTypeSecondary:
		valueColor = ColorText(theme.Secondary)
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
			borderColor, Bleach,
			fmt.Sprintf("%s%s%s", valueColor, trimmed, Bleach),
			borderColor, Bleach,
		))
		if widthLocal := utf8.RuneCountInString(Printable(trimmed)); widthLocal > width {
			width = widthLocal
		}
		builder.WriteString(content + "\n")
	}
	body := builder.String()
	builder.Reset()
	builder.WriteString(fmt.Sprintf("%s╔%s", borderColor, Bleach))
	builder.WriteString(fmt.Sprintf("%s%s%s", borderColor, strings.Repeat("═", width+2), Bleach))
	builder.WriteString(fmt.Sprintf("%s╗%s\n", borderColor, Bleach))
	builder.WriteString(body)
	builder.WriteString(fmt.Sprintf("%s╚%s", borderColor, Bleach))
	builder.WriteString(fmt.Sprintf("%s%s%s", borderColor, strings.Repeat("═", width+2), Bleach))
	builder.WriteString(fmt.Sprintf("%s╝%s", borderColor, Bleach))
	builder.WriteString("\n")
	return builder.String()
}
