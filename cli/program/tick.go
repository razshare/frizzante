package program

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/events"

func Tick() {
	State.Mutex.Lock()
	defer State.Mutex.Unlock()
	if State.QueuedEvent == nil {
		State.QueuedEvent = &events.Tick
	}
}
