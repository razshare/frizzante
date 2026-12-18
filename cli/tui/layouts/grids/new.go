package grids

import (
	"math"
	"strings"
	"unicode/utf8"
	"weak"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func New(justify, align bool) *Grid {
	tracker := make(map[string]bool)
	var justifyComponent = func(screen *screens.Screen, event events.Event, component *components.Component) string {
		type Line struct {
			Width int
			Value string
		}
		original := component.Render(event)
		var componentWidth int
		var lines []Line
		for value := range strings.SplitSeq(original, "\n") {
			line := Line{
				Width: utf8.RuneCountInString(sprint.Printable(value)),
				Value: value,
			}
			componentWidth = max(componentWidth, line.Width)
			lines = append(lines, line)
		}
		const HorizontalSpacer = " "
		var builder strings.Builder
		screen.Mutex.Lock()
		screenWidth := screen.Width
		screen.Mutex.Unlock()
		for _, line := range lines {
			deltaWidth := screenWidth - componentWidth
			var horizontalFiller string
			if deltaWidth > 0 {
				horizontalFiller = strings.Repeat(HorizontalSpacer, int(math.Floor(float64(deltaWidth/2))))
				builder.WriteString(horizontalFiller)
			}
			builder.WriteString(line.Value)
			if deltaWidth > 0 {
				builder.WriteString(horizontalFiller)
			}
			builder.WriteString("\n")
		}
		return builder.String()
	}
	var alignContent = func(screen *screens.Screen, event events.Event, original string) string {
		var contentHeight int
		var lines []string
		for value := range strings.SplitSeq(original, "\n") {
			contentHeight++
			lines = append(lines, value)
		}
		const VerticalSpacer = "\n"
		var builder strings.Builder
		screen.Mutex.Lock()
		deltaHeight := screen.Height - contentHeight
		screen.Mutex.Unlock()
		var verticalFiller string
		if deltaHeight > 0 {
			verticalFiller = strings.Repeat(VerticalSpacer, int(math.Floor(float64(deltaHeight/2))))
			builder.WriteString(verticalFiller)
		}
		for _, line := range lines {
			builder.WriteString(line)
			builder.WriteString("\n")
		}
		if deltaHeight > 0 {
			builder.WriteString(verticalFiller)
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
					if mounted, tracked := tracker[component.Id]; !tracked || !mounted {
						tracker[component.Id] = true
						if component.OnMount != nil {
							component.OnMount()
						}
					}
					if justify {
						builder.WriteString(justifyComponent(screen, event, component))
					} else {
						builder.WriteString(component.Render(event))
					}
				}
			}
			if align {
				return alignContent(screen, event, builder.String())
			}
			return builder.String()
		},
	}
}
