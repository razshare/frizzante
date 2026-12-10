package console

func AppHistoryRegister(app *App) string {
	app.History.Mutex.Lock()
	defer app.History.Mutex.Unlock()
	if length := len(app.History.Items); length <= 0 {
		return ""
	}
	return History(HistoryOptions{
		Id:    "HISTORY",
		Theme: app.Theme,
		Items: app.History.Items,
	})
}
