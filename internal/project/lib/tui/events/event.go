package events

type Event struct {
	Width  int
	Height int
	Data   []byte
	Type   EventType
}
