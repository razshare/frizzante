package animations

import "time"

func Register(id string, rfr time.Duration, frm ...string) {
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	anm := &Animation{Id: id, Frames: frm, Refresh: rfr}
	Registrations.Items = append(Registrations.Items, anm)
	return
}
