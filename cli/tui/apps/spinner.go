package apps

//func AppSpinnerRegister(app *App) string {
//	app.Mutex.Lock()
//	defer app.Mutex.Unlock()
//	return Spinner(SpinnerOptions{
//		Id:       "pending...",
//		Frames:   []string{"⯌ ", "⯏ ", "⯎ ", "⯍ "},
//		Messages: app.Spinner.Messages,
//		Theme:    app.Theme,
//		OnDrawEnd: func() {
//			go func() {
//				time.Sleep(1 * time.Second)
//				AppTick(app)
//			}()
//		},
//	})
//}
