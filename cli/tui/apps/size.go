package apps

func Size(app *App) (width int, height int) {
	app.Mutex.Lock()
	defer app.Mutex.Unlock()
	width = app.Width
	height = app.Height
	return
}
