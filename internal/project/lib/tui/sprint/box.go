package sprint

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Box(options BoxOptions) string {
	value := options.Value
	theme := options.Theme
	var borderColor string
	switch options.BorderType {
	case BoxTypeSuccess:
		borderColor = Color(theme.Success)
	case BoxTypeDanger:
		borderColor = Color(theme.Danger)
	case BoxTypeWarning:
		borderColor = Color(theme.Warning)
	case BoxTypeInfo:
		borderColor = Color(theme.Info)
	case BoxTypeTip:
		borderColor = Color(theme.Tip)
	case BoxTypePrimary:
		borderColor = Color(theme.Primary)
	case BoxTypeSecondary:
		borderColor = Color(theme.Secondary)
	}
	var valueColor string
	switch options.ValueType {
	case BoxTypeSuccess:
		valueColor = Color(theme.Success)
	case BoxTypeDanger:
		valueColor = Color(theme.Danger)
	case BoxTypeWarning:
		valueColor = Color(theme.Warning)
	case BoxTypeInfo:
		valueColor = Color(theme.Info)
	case BoxTypeTip:
		valueColor = Color(theme.Tip)
	case BoxTypePrimary:
		valueColor = Color(theme.Primary)
	case BoxTypeSecondary:
		valueColor = Color(theme.Secondary)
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
		if widthLocal := utf8.RuneCountInString(console.Printable(trimmed)); widthLocal > width {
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
