package program

func SpinStart(key, value string) {
	State.Mutex.Lock()
	defer State.Mutex.Unlock()
	if State.PendingMessages == nil {
		State.PendingMessages = make(map[string]string)
	}
	State.PendingMessages[key] = value
}
