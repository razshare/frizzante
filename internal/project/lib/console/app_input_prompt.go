package console

func AppInputPrompt(app *App, message string) string {
	app.Mutex.Lock()
	if app.Input.Value == nil {
		app.Input.Value = make(chan string)
	}
	app.Input.Id = message
	app.Input.Active = true
	app.Input.Quit = false
	app.Mutex.Unlock()
	value := <-app.Input.Value
	return value
}
