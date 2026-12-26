package input

import (
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func New(tik events.Ticker, thm console.Theme, fil string, wdt int) *Component {
	type Mode int
	const ModeString Mode = 0
	const ModeBoolean Mode = 1
	var mod Mode
	var msg string
	var mut sync.Mutex
	var excl = true
	var done = make(chan struct{}, 1)
	var bval = stores.New(false)
	var sval = stores.New("")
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
				bval.Set(false)
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = bval.Get()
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
				sval.Set("")
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = sval.Get()
			return
		},
		Update: func(ev events.Event) {
			switch mod {
			case ModeBoolean:
				switch true {
				case events.Is(ev, keys.Enter):
					done <- struct{}{}
				case events.Is(ev, 'y'):
					bval.Set(true)
					done <- struct{}{}
				case events.Is(ev, 'n'):
					bval.Set(false)
					done <- struct{}{}
				case events.Is(ev, keys.ArrowLeft...) ||
					events.Is(ev, keys.CtrlArrowLeft...) ||
					events.Is(ev, keys.ArrowRight...) ||
					events.Is(ev, keys.CtrlArrowRight...):
					bval.Set(!bval.Get())
				}
			case ModeString:
				switch true {
				case events.Is(ev, keys.Enter):
					done <- struct{}{}
				case events.Is(ev, keys.Escape):
					sval.Set("")
					done <- struct{}{}
				case events.Is(ev, keys.Backspace):
					if c := len(sval.Get()); c > 0 {
						sval.Set(sval.Get()[:c-1])
					}
				case events.Is(ev, keys.CtrlBackspace):
					if c := len(sval.Get()); c > 0 {
						var off int
						for i := c - 1; i >= 0; i-- {
							if ch := sval.Get()[i]; ch == ' ' {
								off = i
								break
							}

						}
						sval.Set(sval.Get()[:off])
					}
				default:
					sval.Set(text.Printable(sval.Get() + string(ev.Data)))
				}
			}
		},
		Render: func(ev events.Event) string {
			switch mod {
			case ModeBoolean:
				return draw.Confirm(draw.ConfirmOptions{
					Title:  msg,
					Theme:  thm,
					Width:  wdt,
					Filler: fil,
					Value:  bval.Get(),
				})
			case ModeString:
				return draw.Input(draw.InputOptions{
					Title:  msg,
					Theme:  thm,
					Width:  wdt,
					Filler: fil,
					Value:  sval.Get(),
				})
			}
			return ""
		},
	}
}
