package animations

func Register(id string, frames ...string) {
	Map.Mutex.Lock()
	defer Map.Mutex.Unlock()
	if Map.Items == nil {
		Map.Items = make(map[string]*Animation)
	}
	Map.Items[id] = &Animation{Frames: frames}
	return
}
