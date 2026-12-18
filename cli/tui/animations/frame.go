package animations

import (
	"fmt"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Frame(id string, onNextFrameAvailable func()) string {
	type State struct {
		Index  int
		Booked bool
	}
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	for _, animation := range Registrations.Items {
		animation.Mutex.Lock()
		if animation.Id == id {
			var frame string
			count := len(animation.Frames)
			index, setIndex := stores.Value[int](fmt.Sprintf("animations/%s/index", id))
			if booked, setBooked := stores.Value[bool](fmt.Sprintf("animations/%s/booked", id)); !booked() {
				setBooked(true)
				go func() {
					time.Sleep(animation.Refresh)
					setIndex((index() + 1) % count)
					onNextFrameAvailable()
					setBooked(false)
				}()
			}
			frame = animation.Frames[index()%count]
			animation.Mutex.Unlock()
			return frame
		}
		animation.Mutex.Unlock()
	}
	return ""
}
