package sprint

import (
	"image/color"
	"strings"
)

func Message(
	labelBackgroundColor color.RGBA,
	labelTextColor color.RGBA,
	textColor color.RGBA,
	label string,
	text string,
) string {
	const Spacer = " "
	var labelBackgroundColorString = Background(labelBackgroundColor)
	var labelTextColorString = Color(labelTextColor)
	var textColorString = Color(textColor)
	lines := strings.Split(text, "\n")
	width := len(label) + 2
	var builder strings.Builder
	for i, line := range lines {
		if i == 0 {
			builder.WriteString(labelBackgroundColorString)
			builder.WriteString(labelTextColorString)
			builder.WriteString(Bold)
			builder.WriteString(Spacer)
			builder.WriteString(label)
			builder.WriteString(Spacer)
			builder.WriteString(Bleach)
			builder.WriteString(Spacer)
			builder.WriteString(textColorString)
			builder.WriteString(line)
			builder.WriteString(Bleach)
		} else {
			builder.WriteString("\n")
			builder.WriteString(labelBackgroundColorString)
			builder.WriteString(strings.Repeat(Spacer, width))
			builder.WriteString(Bleach)
			builder.WriteString(Spacer)
			builder.WriteString(textColorString)
			builder.WriteString(line)
			builder.WriteString(Bleach)
		}
	}
	return builder.String()
}
