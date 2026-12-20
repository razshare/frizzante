package input

import (
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
)

func New(tik func(), thm console.Theme) *Component {
	type Mode int
	const tmo Mode = 0
	const cmo Mode = 1
	var mod Mode
	var msg string
	var txt = make(chan string, 1)
	var con = make(chan bool, 1)
	var mut sync.Mutex
	exc := true
	return &Component{
		Id:   uuid.New().String(),
		Mode: components.ModeStack,
		Confirm: func(usr string) (val bool) {
			mut.Lock()
			mod = cmo
			msg = usr
			exc = false
			defer func() {
				mod = tmo
				msg = ""
				exc = true
				mut.Unlock()
				go tik()
			}()
			go tik()
			val = <-con
			return
		},
		Exclude: func() bool { return exc },
		Text: func(usr string) (val string) {
			mut.Lock()
			mod = tmo
			msg = usr
			exc = false
			defer func() {
				mod = tmo
				msg = ""
				exc = true
				mut.Unlock()
				go tik()
			}()
			go tik()
			val = <-txt
			return
		},
		Draw: func(ev events.Event) string {
			switch mod {
			case cmo:
				return draw.Confirm(draw.ConfirmOptions{
					Title:      msg,
					Event:      ev,
					Theme:      thm,
					OnActivate: func(val bool) { con <- val },
				})
			case tmo:
				return draw.Input(draw.InputOptions{
					Title:      msg,
					Event:      ev,
					Theme:      thm,
					OnActivate: func(val string) { txt <- val },
				})
			}
			return ""
		},
	}
}
