package histories

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/storage"
)

func Component(
	dispatcher chan events.Event,
	screen *screens.Screen,
	history *History,
	theme console.Theme,
	height int,
) components.Component {
	focus, setFocus := storage.Value[string]("app/focus")
	return components.Component{
		Render: func(event events.Event) string {
			disabled := focus() != "history"
			var items []string
			history.Mutex.Lock()
			for _, item := range history.Items {
				items = append(items, item)
			}
			history.Mutex.Unlock()
			return sprint.History(sprint.HistoryOptions{
				Disabled: disabled,
				Title:    "history",
				Items:    items,
				Height:   height,
				Screen:   screen,
				Theme:    theme,
				Event:    event,
				OnDeactivate: func() {
					setFocus("menu")
					go events.Tick(dispatcher)
				},
			})
		},
	}
}
