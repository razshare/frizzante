package apps

import (
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

// New creates a new tui app.
func New(dis chan events.Event, in, out *os.File) (app *App, err error) {
	var rst func() error
	if rst, err = console.Raw(in); err != nil {
		return
	}
	const MoveToTopLeft = "\033[H"
	const UseAlternate = "\x1b[?1049h"
	const HideCursor = "\033[?25l"
	_, _ = out.WriteString(UseAlternate)
	_, _ = out.WriteString(MoveToTopLeft)
	_, _ = out.WriteString(HideCursor)
	app = &App{
		Dispatcher: dis,
		Stop:       make(chan struct{}),
		Reset:      rst,
		Stdout:     out,
		Stdin:      in,
	}
	var end bool
	go func() {
		<-app.Stop
		end = true
	}()
	go func() {
		for {
			app.Mutex.Lock()
			if end {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			d := make([]byte, 9)
			_, _ = in.Read(d)
			app.Mutex.Lock()
			if end {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			dis <- events.Event{Type: events.EventTypeData, Data: d}
		}
	}()
	go func() { dis <- events.Event{Type: events.EventTypeStart} }()
	return
}
