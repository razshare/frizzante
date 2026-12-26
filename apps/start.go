package apps

import (
	"github.com/razshare/frizzante/v2/console"
	"github.com/razshare/frizzante/v2/events"
	"github.com/razshare/frizzante/v2/layouts"
	"github.com/razshare/frizzante/v2/workspaces"
)

func Start(app *App, dis chan events.Event, scr *workspaces.Workspace, lay layouts.Layout) {
	for {
		ev := <-dis
		scr.Width, scr.Height, _ = console.Size(app.Stdout.Fd())
		Render(app, scr, lay.Render(scr, ev))
	}
}
