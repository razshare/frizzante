package render

import (
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Update(options UpdateOptions) Frame {
	var lines []string
	var followsCarriageReturn bool
	var builder strings.Builder
	var currentVisible []string
	var currentInvisible []string
	for _, character := range options.Content {
		if character == console.LineFeed {
			if !followsCarriageReturn {
				builder.WriteRune(console.CarriageReturn)
			}
			builder.WriteRune(character)
			line := builder.String()
			lineLength := len(line)
			lines = append(lines, line[:lineLength-2])
			builder.Reset()
			continue
		}
		builder.WriteRune(character)
		followsCarriageReturn = character == console.CarriageReturn
	}
	currentVisibleLength := min(options.Event.Height, len(lines)-len(options.PreviousFrame.Invisible))
	currentVisibleOffset := len(lines) - currentVisibleLength
	currentVisible = lines[currentVisibleOffset:]
	currentInvisible = lines[:currentVisibleOffset]
	return Frame{
		Invisible: currentInvisible,
		Visible:   currentVisible,
	}
}
