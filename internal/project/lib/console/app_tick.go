package console

func AppTick(app *App) {
	app.Mutex.Lock()
	defer app.Mutex.Unlock()
	if app.QueuedEvent == nil {
		app.QueuedEvent = &AppEvent{Type: AppEventTypeTick}
	}
}
