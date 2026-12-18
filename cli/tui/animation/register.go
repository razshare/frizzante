package animation

func Register(id string, frames ...string) (unset func()) {
	Groups.Mutex.Lock()
	defer Groups.Mutex.Unlock()
	if Groups.Items == nil {
		Groups.Items = make(map[string]*Registration)
	}
	done := make(chan struct{})
	animation := &Registration{Frames: frames}
	Groups.Items[id] = animation
	unset = func() { done <- struct{}{} }
	return
}
