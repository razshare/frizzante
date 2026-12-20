package input

import (
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/values"
)

func New(tik func(), thm console.Theme) *Component {
	type Mode int
	const ModeString Mode = 0
	const ModeBoolean Mode = 1
	var mod Mode
	var msg string
	var mut sync.Mutex
	var excl = true
	var done = make(chan struct{}, 1)
	var bval, setBval = values.Async(false)
	var sval, setSval = values.Async("")
	return &Component{
		Id:   uuid.New().String(),
		Mode: components.ModeStack,
		Confirm: func(usr string) (val bool) {
			mut.Lock()
			mod = ModeBoolean
			msg = usr
			excl = false
			defer func() {
				mod = ModeString
				msg = ""
				excl = true
				setBval(false)
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = bval()
			return
		},
		Exclude: func() bool { return excl },
		Text: func(usr string) (val string) {
			mut.Lock()
			mod = ModeString
			msg = usr
			excl = false
			defer func() {
				mod = ModeString
				msg = ""
				excl = true
				setSval("")
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = sval()
			return
		},
		Update: func(ev events.Event) {
			switch mod {
			case ModeBoolean:
				switch true {
				case events.Is(ev, keys.Enter):
					done <- struct{}{}
				case events.Is(ev, 'y'):
					setBval(true)
					done <- struct{}{}
				case events.Is(ev, 'n'):
					setBval(false)
					done <- struct{}{}
				case events.Is(ev, keys.ArrowLeft...) ||
					events.Is(ev, keys.CtrlArrowLeft...) ||
					events.Is(ev, keys.ArrowRight...) ||
					events.Is(ev, keys.CtrlArrowRight...):
					setBval(!bval())
				}
			case ModeString:
				switch true {
				case events.Is(ev, keys.Enter):
					done <- struct{}{}
				case events.Is(ev, keys.Escape):
					setSval("")
					done <- struct{}{}
				case events.Is(ev, keys.Backspace):
					if c := len(sval()); c > 0 {
						setSval(sval()[:c-1])
					}
				case events.Is(ev, keys.CtrlBackspace):
					if c := len(sval()); c > 0 {
						var off int
						for i := c - 1; i >= 0; i-- {
							if ch := sval()[i]; ch == ' ' {
								off = i
								break
							}

						}
						setSval(sval()[:off])
					}
				default:
					setSval(draw.Printable(sval() + string(ev.Data)))
				}
			}
		},
		Draw: func(ev events.Event) string {
			switch mod {
			case ModeBoolean:
				return draw.Confirm(draw.ConfirmOptions{
					Title: msg,
					Theme: thm,
					Value: bval(),
				})
			case ModeString:
				return draw.Input(draw.InputOptions{
					Title: msg,
					Theme: thm,
					Value: sval(),
				})
			}
			return ""
		},
	}
}
