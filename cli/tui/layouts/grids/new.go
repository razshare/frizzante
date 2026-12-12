package grids

import (
	"math"
	"strings"
	"unicode/utf8"
	"weak"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

func New() *Grid {
	var center = func(screen *screens.Screen, event events.Event, component *components.Component) string {
		type Line struct {
			Width int
			Value string
		}
		original := component.Render(event)
		var width int
		var lines []Line
		for value := range strings.SplitSeq(original, "\n") {
			line := Line{
				Width: utf8.RuneCountInString(console.Printable(value)),
				Value: value,
			}
			width = max(width, line.Width)
			lines = append(lines, line)
		}
		const Spacer = " "
		var builder strings.Builder
		screen.Mutex.Lock()
		screenWidth := screen.Width
		screen.Mutex.Unlock()
		for _, line := range lines {
			delta := screenWidth - width
			var filler string
			if delta > 0 {
				filler = strings.Repeat(Spacer, int(math.Floor(float64(delta/2))))
				builder.WriteString(filler)
			}
			builder.WriteString(line.Value)
			if delta > 0 {
				builder.WriteString(filler)
			}
			builder.WriteString("\n")
		}
		return builder.String()
	}
	var builder strings.Builder
	return &Grid{
		Positions: make(map[weak.Pointer[components.Component]]Point),
		Function: func(screen *screens.Screen, event events.Event) string {
			builder.Reset()
			screen.Mutex.Lock()
			var sections [][]*components.Component
			for index, component := range screen.Items {
				if component.Mode == components.ComponentModeDefault || index == 0 {
					stack := make([]*components.Component, 1)
					stack[0] = component
					sections = append(sections, stack)
				} else if component.Mode == components.ComponentModeStack {
					sections[index-1] = append(sections[index-1], component)
				}
			}
			screen.Mutex.Unlock()
			for _, section := range sections {
				if counter := len(section); counter == 0 {
					continue
				} else {
					component := section[counter-1]
					value := center(screen, event, component)
					builder.WriteString(value)
				}
			}
			return builder.String()
		},
	}
}
