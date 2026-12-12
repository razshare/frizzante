package events

func Tick(dispatcher chan Event) {
	dispatcher <- Event{Type: EventTypeTick}
}
