package console

type Event struct {
	Data []byte
	Type EventType
	App  *App
}
