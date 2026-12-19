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
	onValueAvailable func(),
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
			})
		},
	})
	defer remove()
	value := <-result
	onValueAvailable()
	return value
}
