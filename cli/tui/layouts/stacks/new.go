package stacks

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

func New() *Stack {
	var builder strings.Builder
	tracker := make(map[string]bool)
	return &Stack{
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
					builder.WriteString(component.Render(event))
				}
			}
			return builder.String()
		},
	}
}
