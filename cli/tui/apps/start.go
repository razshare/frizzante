package apps

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/layouts"
)

func Start(app *App, layout layouts.Function) {
	for event := <-app.Dispatcher; !events.Is(event, keys.CtrlC); event = <-app.Dispatcher {
		Render(app, layout(event))
	}
}
