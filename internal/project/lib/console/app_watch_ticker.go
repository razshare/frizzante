package console

import "time"

func AppConsumeEvents(app *App, delay time.Duration) {
	if app.Ticker == nil {
		app.Mutex.Lock()
		app.Ticker = time.NewTicker(delay)
		app.Mutex.Unlock()
	} else {
		app.Ticker.Reset(delay)
	}
	for {
		select {
		case <-app.Ticker.C:
			app.Mutex.Lock()
			if queued := app.QueuedEvent; queued != nil {
				app.QueuedEvent = nil
				go func() { app.IncomingEvent <- *queued }()
			}
			app.Mutex.Unlock()
		case <-app.Stop:
			return
		}
	}
}
