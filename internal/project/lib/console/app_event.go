package console

type AppEvent struct {
	Width  int
	Height int
	Data   []byte
	Type   AppEventType
}
