package animations

import (
	"fmt"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Frame(id string, nxt func()) string {
	Registrations.Mutex.Lock()
	defer Registrations.Mutex.Unlock()
	for _, anm := range Registrations.Items {
		anm.Mutex.Lock()
		if anm.Id == id {
			var frm string
			c := len(anm.Frames)
			i, setI := stores.Global[int](fmt.Sprintf("animations/%s/index", id))
			if bkd, setBkd := stores.Global[bool](fmt.Sprintf("animations/%s/booked", id)); !bkd() {
				setBkd(true)
				go func() {
					time.Sleep(anm.Refresh)
					setI((i() + 1) % c)
					nxt()
					setBkd(false)
				}()
			}
			frm = anm.Frames[i()%c]
			anm.Mutex.Unlock()
			return frm
		}
		anm.Mutex.Unlock()
	}
	return ""
}
