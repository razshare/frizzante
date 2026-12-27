package animations

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

func Frame(id string, tik events.Ticker) (frm string) {
	regs, rlsRegs := Registrations.Acquire()
	defer rlsRegs()
	for _, reg := range *regs {
		anim, rlsAnim := reg.Acquire()
		if (*anim).Id != id {
			rlsAnim()
			continue
		}
		frm = (*anim).Frames[(*anim).Index]
		if !(*anim).Booked {
			(*anim).Booked = true
			rfr := (*anim).Refresh
			rlsAnim()
			go func() {
				time.Sleep(rfr)
				anim2, rlsAnim2 := reg.Acquire()
				defer rlsAnim2()
				(*anim2).Index = ((*anim2).Index + 1) % len((*anim2).Frames)
				tik()
				(*anim2).Booked = false
			}()
		} else {
			rlsAnim()
		}
		return
	}
	return ""
}
