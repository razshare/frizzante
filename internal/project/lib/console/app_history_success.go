package console

func AppHistorySuccess(app *App, args ...any) {
	AppHistoryLog(app, Success(app.Theme, args...))
}
