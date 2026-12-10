package console

import (
	"github.com/charmbracelet/x/term"
)

func AppNextEvent(app *App) (event AppEvent) {
	select {
	case eventLocal := <-app.IncomingEvent:
		event.Type = eventLocal.Type
		event.Data = eventLocal.Data
		event.Width, event.Height, _ = term.GetSize(app.Stdout.Fd())
	case event.Data = <-app.IncomingData:
		event.Type = AppEventTypeData
		event.Width, event.Height, _ = term.GetSize(app.Stdout.Fd())
	}
	return
}
