package animation

func Get(id string) string {
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	for _, animation := range Registrations.Items {
		if animation.Id == id {
			return animation.Frame
		}
	}
	return ""
}
