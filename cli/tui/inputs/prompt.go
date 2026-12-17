package inputs

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Prompt(
	dispatcher chan events.Event,
	screen *screens.Screen,
	theme console.Theme,
	message string,
) string {
	result := make(chan string)
	remove := screens.Add(screen, components.Component{
		Mode: components.ComponentModeStack,
		Render: func(event events.Event) string {
			return sprint.Input(sprint.InputOptions{
				Id:    message,
				Event: event,
				Theme: theme,
				OnActivate: func(value string) {
					result <- value
				},
				OnDeactivate: func() {
					result <- ""
				},
			})
		},
	})
	defer remove()
	go events.Tick(dispatcher)
	value := <-result
	go events.Tick(dispatcher)
	return value
}
