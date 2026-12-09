package spinners

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func New(options Options) string {
	onDrawEnd := options.OnDrawEnd
	if onDrawEnd == nil {
		onDrawEnd = func() {
			// Noop.
		}
	}
	frameIndex := stores.Get[int](options.Id)
	defer func() {
		*frameIndex++
		*frameIndex %= len(options.Frames)
		onDrawEnd()
	}()
	const Spacer = " "
	var builder strings.Builder
	draw := func(width int) string {
		builder.Reset()
		builder.WriteString(console.ColorBackground(options.Theme.Info))
		builder.WriteString(console.ColorText(options.Theme.InfoDark))
		title := fmt.Sprintf(
			"%s┏ⴵ %s%s %s%s",
			Spacer,
			console.Bold,
			options.Id,
			options.Frames[*frameIndex],
			Spacer,
		)
		builder.WriteString(title)
		if delta := width - utf8.RuneCountInString(console.Printable(title)); delta > 0 {
			builder.WriteString(strings.Repeat(Spacer, delta))
		}
		builder.WriteString(console.Bleach)
		builder.WriteString("\n")
		for _, message := range options.Messages {
			var counter int
			for line := range strings.SplitSeq(message, "\n") {
				counter++
				builder.WriteString(console.ColorBackground(options.Theme.Info))
				builder.WriteString(console.ColorText(options.Theme.InfoDark))
				lineLocal := fmt.Sprintf("%s│  %s%s", Spacer, line, Spacer)
				builder.WriteString(lineLocal)
				if delta := width - utf8.RuneCountInString(console.Printable(lineLocal)); delta > 0 {
					builder.WriteString(strings.Repeat(Spacer, delta))
				}
				builder.WriteString(console.Bleach)
				builder.WriteString("\n")
			}
		}
		builder.WriteString(console.ColorBackground(options.Theme.Info))
		builder.WriteString(console.ColorText(options.Theme.InfoDark))
		tail := fmt.Sprintf("%s•%s", Spacer, Spacer)
		builder.WriteString(tail)
		if delta := width - utf8.RuneCountInString(console.Printable(tail)); delta > 0 {
			builder.WriteString(strings.Repeat(Spacer, delta))
		}
		builder.WriteString(console.Bleach)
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
