package sprint

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Spinner(options SpinnerOptions) string {
	onDrawEnd := options.OnDrawEnd
	if onDrawEnd == nil {
		onDrawEnd = func() {
			// Noop.
		}
	}
	frameIndex, setFrameIndex := console.Store[int](options.Id)
	defer setFrameIndex(frameIndex)
	defer func() {
		frameIndex++
		frameIndex %= len(options.Frames)
		onDrawEnd()
	}()
	const Spacer = " "
	var builder strings.Builder
	draw := func(width int) string {
		builder.Reset()
		builder.WriteString(Background(options.Theme.Info))
		builder.WriteString(Color(options.Theme.InfoDark))
		title := fmt.Sprintf(
			"%s┏ⴵ %s%s %s%s",
			Spacer,
			Bold,
			options.Id,
			options.Frames[frameIndex],
			Spacer,
		)
		builder.WriteString(title)
		if delta := width - utf8.RuneCountInString(console.Printable(title)); delta > 0 {
			builder.WriteString(strings.Repeat(Spacer, delta))
		}
		builder.WriteString(Bleach)
		builder.WriteString("\n")
		for _, message := range options.Messages {
			var counter int
			for line := range strings.SplitSeq(message, "\n") {
				counter++
				builder.WriteString(Background(options.Theme.Info))
				builder.WriteString(Color(options.Theme.InfoDark))
				lineLocal := fmt.Sprintf("%s│  %s%s", Spacer, line, Spacer)
				builder.WriteString(lineLocal)
				if delta := width - utf8.RuneCountInString(console.Printable(lineLocal)); delta > 0 {
					builder.WriteString(strings.Repeat(Spacer, delta))
				}
				builder.WriteString(Bleach)
				builder.WriteString("\n")
			}
		}
		builder.WriteString(Background(options.Theme.Info))
		builder.WriteString(Color(options.Theme.InfoDark))
		tail := fmt.Sprintf("%s•%s", Spacer, Spacer)
		builder.WriteString(tail)
		if delta := width - utf8.RuneCountInString(console.Printable(tail)); delta > 0 {
			builder.WriteString(strings.Repeat(Spacer, delta))
		}
		builder.WriteString(Bleach)
		builder.WriteString("\n")
		return builder.String()
	}
	var width int
	for line := range strings.SplitSeq(draw(0), "\n") {
		if widthLine := utf8.RuneCountInString(console.Printable(line)); widthLine > width {
			width = widthLine
		}
	}
	return draw(width)
}
