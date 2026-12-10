package console

func AppHistoryWarning(app *App, args ...any) {
	AppHistoryLog(app, Warning(app.Theme, args...))
}
