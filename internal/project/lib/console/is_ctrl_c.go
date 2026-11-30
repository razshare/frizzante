package console

func IsCtrlC(event Event) bool {
	return event.Type == EventTypeModifierCtrl && IsKey(IsKeyOptions{Event: event, Key: []byte{'c'}})
}
