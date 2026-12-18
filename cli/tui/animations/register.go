package animations

import "time"

func Register(id string, refresh time.Duration, frames ...string) {
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	animation := &Animation{Id: id, Frames: frames, Refresh: refresh}
	Registrations.Items = append(Registrations.Items, animation)
	return
}
