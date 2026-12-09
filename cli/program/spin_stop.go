package program

func SpinStop(key string) {
	State.Mutex.Lock()
	defer State.Mutex.Unlock()
	if State.PendingMessages == nil {
		return
	}
	delete(State.PendingMessages, key)
}
