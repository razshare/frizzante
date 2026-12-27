package apps

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/layouts"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/workspaces"
)

func Start(app *App, dis chan events.Event, scr *workspaces.Workspace, lay layouts.Layout) {
	for {
		ev := <-dis
		scr.Width, scr.Height, _ = console.Size(app.Stdout.Fd())
		Render(app, scr, lay.Render(scr, ev))
	}
}
