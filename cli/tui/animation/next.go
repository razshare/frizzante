package animation

import (
	"time"

	"github.com/razshare/frizzante/v2/cli/tui/events"
)

func Next(dispatcher chan events.Event, id string, delay time.Duration) {
	Groups.Mutex.Lock()
	defer Groups.Mutex.Unlock()
	if animation, exists := Groups.Items[id]; exists {
		animation.Mutex.Lock()
		defer animation.Mutex.Unlock()
		if animation.Booked {
			return
		}
		animation.Booked = true
		animation.Index = (animation.Index + 1) % len(animation.Frames)
		go func() {
			time.Sleep(delay)
			events.Tick(dispatcher)
			animation.Mutex.Lock()
			defer animation.Mutex.Unlock()
			animation.Booked = false
		}()
	}
}
