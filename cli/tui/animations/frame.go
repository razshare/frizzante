package animations

import "time"

func Frame(id string, nxt func()) (frm string) {
	regs, _, rlsRegs := Registrations.Acquire()
	defer rlsRegs()
	for _, reg := range regs {
		anim, setAnim, rlsAnim := reg.Acquire()
		if anim.Id != id {
			rlsAnim()
			continue
		}
		frm = anim.Frames[anim.Index]
		if !anim.Booked {
			anim.Booked = true
			rfr := anim.Refresh
			setAnim(anim)
			rlsAnim()
			go func() {
				time.Sleep(rfr)
				anim2, setAnim2, rlsAnim2 := reg.Acquire()
				defer rlsAnim2()
				defer func() { setAnim2(anim2) }()
				anim2.Index = (anim2.Index + 1) % len(anim2.Frames)
				nxt()
				anim2.Booked = false
			}()
		} else {
			rlsAnim()
		}
		return
	}
	return ""
}
