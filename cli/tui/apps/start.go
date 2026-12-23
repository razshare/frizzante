package apps

import (
	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/layouts"
	"github.com/razshare/frizzante/v2/cli/tui/workspaces"
)

func Start(app *App, dis chan events.Event, scr *workspaces.Workspace, lay layouts.Layout) {
	for {
		ev := <-dis
		scr.Width, scr.Height, _ = term.GetSize(app.Stdout.Fd())
		Render(app, scr, lay.Render(scr, ev))
	}
}
