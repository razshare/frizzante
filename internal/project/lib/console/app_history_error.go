package console

func AppHistoryError(app *App, args ...any) {
	AppHistoryLog(app, Error(app.Theme, args...))
}
