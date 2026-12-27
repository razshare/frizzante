package apps

func Stop(app *App) {
	const UseOriginal = "\x1b[?1049l"
	const ShowCursor = "\033[?25h"
	if app.Reset != nil {
		_ = app.Reset()
	}
	defer func() {
		_, _ = app.Stdout.WriteString(UseOriginal)
		_, _ = app.Stdout.WriteString(ShowCursor)
	}()
	app.Stop <- struct{}{}
}
