package apps

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

func Start(app *App, screen *screens.Screen) {
	var builder strings.Builder
	for event := <-app.Dispatcher; !events.Is(event, keys.CtrlC); event = <-app.Dispatcher {
		builder.Reset()
		screen.Mutex.Lock()
		var sections [][]*screens.Component
		for index, component := range screen.Items {
			if component.Mode == screens.ComponentModeDefault || index == 0 {
				stack := make([]*screens.Component, 1)
				stack[0] = component
				sections = append(sections, stack)
			} else if component.Mode == screens.ComponentModeStack {
				sections[index-1] = append(sections[index-1], component)
			}
		}
		screen.Mutex.Unlock()
		for _, section := range sections {
			if counter := len(section); counter == 0 {
				continue
			} else {
				component := section[counter-1]
				builder.WriteString(component.Render(event))
			}
		}
		Render(app, builder.String())
	}
}
