package animation

import "time"

func Register(id string, refresh time.Duration, frames ...string) (unset func()) {
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	index := 0
	count := len(frames)
	done := make(chan struct{})
	animation := &Animation{Id: id, Frame: frames[index]}
	go func() {
		ticker := time.NewTicker(refresh)
		for {
			select {
			case <-ticker.C:
				animation.Mutex.Lock()
				index = (index + 1) % count
				animation.Frame = frames[index]
				animation.Mutex.Unlock()
			case <-done:
				return
			}
		}
	}()
	unset = func() { done <- struct{}{} }
	Registrations.Items = append(Registrations.Items, animation)
	return
}
