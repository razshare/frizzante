package sprint

import (
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

func Animation(dispatcher chan events.Event, delay time.Duration, frames ...string) (frame string, stop chan struct{}) {
	id := strings.Join(frames, ".")
	stop, _ = console.Store[chan struct{}]("animation", id, "stop")
	started, setStarted := console.Store[bool]("animation", id, "started")
	_, setCountFrames := console.Store[int]("animation", id, "countFrames")
	if !started {
		started = true
		setStarted(started)
		go func() {
			ticker := time.NewTicker(delay)
			for {
				select {
				case <-ticker.C:
					countFrames, _ := console.Store[int]("animation", id, "countFrames")
					index, setIndex := console.Store[int]("animation", id, "index")
					index++
					index %= countFrames
					setIndex(index)
					events.Tick(dispatcher)
				case <-stop:
					return
				}
			}
		}()
	}
	index, _ := console.Store[int]("animation", id, "index")
	frame = frames[index]
	setCountFrames(len(frames))
	return
}
