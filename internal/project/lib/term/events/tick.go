package events

func Tick(dis chan Event) {
	dis <- Event{Type: EventTypeTick}
}
