package console

import (
	"time"
)

func SpinnerRegister(app *App) string {
	app.Spinner.Mutex.Lock()
	defer app.Spinner.Mutex.Unlock()
	if len(app.Spinner.Messages) <= 0 {
		return ""
	}
	return Spinner(SpinnerOptions{
		Id:       "pending...",
		Frames:   []string{"⯌ ", "⯏ ", "⯎ ", "⯍ "},
		Messages: app.Spinner.Messages,
		Theme:    app.Theme,
		OnDrawEnd: func() {
			go func() {
				time.Sleep(1 * time.Second)
				AppTick(app)
			}()
		},
	})
}
