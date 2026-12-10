package console

import (
	"time"
)

func AppHistoryLog(app *App, value string) {
	app.History.Mutex.Lock()
	defer app.History.Mutex.Unlock()
	app.History.Items = append(app.History.Items, HistoryItem{
		CreatedAt: time.Now(),
		Value:     value,
	})
}
