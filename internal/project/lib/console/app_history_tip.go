package console

func AppHistoryTip(app *App, args ...any) {
	AppHistoryLog(app, Tip(app.Theme, args...))
}
