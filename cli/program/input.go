package program

func Input(message string) string {
	State.Mutex.Lock()
	if State.MenuInput.Value == nil {
		State.MenuInput.Value = make(chan string)
	}
	State.MenuInput.Id = message
	State.MenuInput.Active = true
	State.MenuInput.Quit = false
	State.Mutex.Unlock()
	value := <-State.MenuInput.Value
	return value
}
