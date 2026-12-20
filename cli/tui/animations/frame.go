package animations

import "time"

func Frame(id string, nxt func()) (frm string) {
	rgs, rrgs := Registrations.Acquire()
	defer rrgs()
	for _, sto := range *rgs {
		anm, ranm := sto.Acquire()
		if (*anm).Id != id {
			ranm()
			continue
		}
		frm = (*anm).Frames[(*anm).Index]
		if !(*anm).Booked {
			(*anm).Booked = true
			rfr := (*anm).Refresh
			ranm()
			go func() {
				time.Sleep(rfr)
				anm, ranm = sto.Acquire()
				defer ranm()
				(*anm).Index = ((*anm).Index + 1) % len((*anm).Frames)
				nxt()
				(*anm).Booked = false
			}()
		} else {
			ranm()
		}
		return
	}
	return ""
}
