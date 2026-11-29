package console

func Error(err error) Event {
	return Event{Type: EventTypeError, Data: []byte(err.Error())}
}
