package animations

import (
	"time"

	"github.com/razshare/frizzante/v2/cli/tui/events"
)

func Play(dispatcher chan events.Event, delay time.Duration) (stop func()) {
	end := make(chan struct{})
	ticker := time.NewTicker(delay)
	stop = func() {
		end <- struct{}{}
		ticker.Stop()
	}
	go func() {
		for {
			select {
			case <-ticker.C:
				Map.Mutex.Lock()
				for _, animation := range Map.Items {
					animation.Index++
					animation.Index %= len(animation.Frames)
				}
				Map.Mutex.Unlock()
				events.Tick(dispatcher)
			case <-end:
				return
			}
		}
	}()
	return
}
