package console

func AppInputRegister(app *App, event AppEvent) string {
	if !app.Input.Active {
		return ""
	}
	return Input(InputOptions{
		Id:    app.Input.Id,
		Event: event,
		Theme: app.Theme,
		OnActivate: func(valueLocal string) {
			go func() {
				defer AppTick(app)
				defer app.Input.Mutex.Unlock()
				app.Input.Mutex.Lock()
				app.Input.Value <- valueLocal
				app.Input.Active = false
				app.Input.Quit = false
			}()
		},
		OnDeactivate: func() {
			go func() {
				defer AppTick(app)
				defer app.Input.Mutex.Unlock()
				app.Input.Mutex.Lock()
				app.Input.Value <- ""
				app.Input.Active = false
				app.Input.Quit = true
			}()
		},
	})
}
