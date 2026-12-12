package confirm

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/libraries"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/sprint"
)

func Prompt(
	dispatcher chan events.Event,
	library *libraries.Library,
	theme console.Theme,
	message string,
) bool {
	result := make(chan bool)
	remove := libraries.Add(library, libraries.Component{
		Mode: libraries.ComponentModeStack,
		Render: func(event events.Event) string {
			return sprint.Confirm(sprint.ConfirmOptions{
				Id:    message,
				Event: event,
				Theme: theme,
				OnActivate: func(value bool) {
					result <- value
				},
				OnDeactivate: func() {
					result <- false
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
