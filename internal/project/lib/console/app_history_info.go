package console

func AppHistoryInfo(app *App, args ...any) {
	AppHistoryLog(app, Info(app.Theme, args...))
}
