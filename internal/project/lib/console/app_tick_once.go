package console

func AppTickOnce(app *App, key string) {
	if ticked := StoreGet[bool]("tick_once", key); *ticked {
		return
	} else {
		*ticked = true
	}
	AppTick(app)
}
