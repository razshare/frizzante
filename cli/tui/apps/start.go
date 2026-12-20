package apps

import (
	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/layouts"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

func Start(app *App, dis chan events.Event, scr *screens.Screen, lay layouts.Layout) {
	for ev := <-dis; !events.Is(ev, keys.CtrlC); ev = <-dis {
		scr.Width, scr.Height, _ = term.GetSize(app.Stdout.Fd())
		Render(app, scr, lay.Render(scr, ev))
	}
}
