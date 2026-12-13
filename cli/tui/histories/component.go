package histories

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Component(
	dispatcher chan events.Event,
	history *History,
	theme console.Theme,
	height int,
) components.Component {
	return components.Component{
		Render: func(event events.Event) string {
			var items []string
			history.Mutex.Lock()
			for _, item := range history.Items {
				items = append(items, item)
			}
			history.Mutex.Unlock()
			return sprint.History(sprint.HistoryOptions{
				Id:         "history",
				Items:      items,
				Height:     height,
				Dispatcher: dispatcher,
				Theme:      theme,
				Event:      event,
			})
		},
	}
}
