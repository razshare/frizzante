package apps

import (
	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/layouts"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

func Start(app *App, screen *screens.Screen, layout layouts.Layout) {
	dispatcher := app.Dispatcher
	for event := <-dispatcher; !events.Is(event, keys.CtrlC); event = <-dispatcher {
		screen.Width, screen.Height, _ = term.GetSize(app.Stdout.Fd())
		Render(app, screen, layout.Function(screen, event))
	}
}
