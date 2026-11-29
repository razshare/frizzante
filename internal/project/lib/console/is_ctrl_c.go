package console

func IsCtrlC(event Event) bool {
	return event.Type == EventTypeModifierCtrl && IsKey(event, 'c')
}
