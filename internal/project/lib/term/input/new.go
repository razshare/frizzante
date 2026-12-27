package input

import (
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
)

func New(tik events.Ticker, thm console.Theme, fil string, wdt int) *Component {
	type Mode int
	const ModeString Mode = 0
	const ModeBoolean Mode = 1
	const ModeSingleChoice Mode = 2
	var mod Mode
	var msg string
	var mut sync.Mutex
	var its []*menu.Item
	var ign = true
	var done = make(chan struct{}, 1)
	var bval = stores.New(false)
	var sval = stores.New("")
	var scval = stores.New("")
	var mnu *menu.Component
	return &Component{
		Id:     uuid.New().String(),
		Mode:   components.ModePop,
		Ignore: func() bool { return ign },
		SingleChoice: func(umsg string, opts []Option) (val string) {
			mut.Lock()
			mod = ModeSingleChoice
			msg = umsg
			its = make([]*menu.Item, 0)
			for _, opt := range opts {
				its = append(its, &menu.Item{
					Id:     opt.Value,
					Render: func() string { return opt.Label },
					OnActivate: func() {
						scval.Set(opt.Value)
						done <- struct{}{}
					},
				})
			}
			ign = false
			defer func() {
				mod = ModeString
				msg = ""
				ign = true
				its = make([]*menu.Item, 0)
				mnu = nil
				scval.Set("")
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = scval.Get()
			return
		},
		Confirm: func(usr string) (val bool) {
			mut.Lock()
			mod = ModeBoolean
			msg = usr
			ign = false
			defer func() {
				mod = ModeString
				msg = ""
				ign = true
				bval.Set(false)
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = bval.Get()
			return
		},
		Text: func(usr string) (val string) {
			mut.Lock()
			mod = ModeString
			msg = usr
			ign = false
			defer func() {
				mod = ModeString
				msg = ""
				ign = true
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
			case ModeSingleChoice:
				if mnu == nil {
					id := uuid.New().String()
					mnu = menu.New(id, msg, tik, thm, stores.New(id), fil, wdt, 3, its)
					if mnu.Update != nil {
						mnu.OnMount()
					}
				}
				if mnu.Update != nil {
					mnu.Update(ev)
				}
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
			case ModeSingleChoice:
				return mnu.Render(ev)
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
