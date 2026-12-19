package confirms

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Prompt(
	screen *screens.Screen,
	theme console.Theme,
	message string,
) bool {
	result := make(chan bool)
	remove := screens.Add(screen, components.Component{
		Mode: components.ComponentModeStack,
		Render: func(event events.Event) string {
			return sprint.Confirm(sprint.ConfirmOptions{
				Id:    message,
				Event: event,
				Theme: theme,
				OnActivate: func(value bool) {
					result <- value
				},
			})
		},
	})
	defer remove()
	value := <-result
	return value
}
