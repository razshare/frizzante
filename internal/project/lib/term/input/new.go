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
	"github.com/razshare/frizzante/v2/internal/project/lib/term/picker"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
)

func New(tik events.Ticker, thm console.Theme, fil string, wdt int) *Component {
	type Mode int
	const ModeString Mode = 0
	const ModeBoolean Mode = 1
	const ModeSingleChoice Mode = 2
	const ModeMultipleChoice Mode = 3
	var mod Mode
	var msg string
	var pfx string
	var sfx string
	var mut sync.Mutex
	var ign = true
	var done = make(chan struct{}, 1)
	var bv = stores.New(false)
	var sv = stores.New("")
	var scv = stores.New("")
	var mit []*menu.Item
	var mnu *menu.Component
	var pit []*picker.Item
	var pik *picker.Component
	var mcv = stores.New(make([]string, 0))
	var txtps = func(umsg string, upfx string, usfx string) (val string) {
		mut.Lock()
		mod = ModeString
		msg = umsg
		pfx = upfx
		sfx = usfx
		ign = false
		defer func() {
			mod = ModeString
			pfx = ""
			sfx = ""
			msg = ""
			ign = true
			sv.Set("")
			mut.Unlock()
			go tik()
		}()
		go tik()
		<-done
		val = pfx + sv.Get() + sfx
		return
	}
	return &Component{
		Id:     uuid.New().String(),
		Mode:   components.ModePop,
		Ignore: func() bool { return ign },
		MultipleChoice: func(umsg string, opts []Option) (vals []string) {
			mut.Lock()
			mod = ModeMultipleChoice
			msg = umsg
			pit = make([]*picker.Item, 0)
			for _, opt := range opts {
				pit = append(pit, &picker.Item{
					Id:     opt.Value,
					Render: func() string { return opt.Label },
				})
			}
			ign = false
			defer func() {
				mod = ModeString
				msg = ""
				ign = true
				pit = make([]*picker.Item, 0)
				pik = nil
				mcv.Set(make([]string, 0))
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			vals = mcv.Get()
			return
		},
		SingleChoice: func(umsg string, opts []Option) (val string) {
			mut.Lock()
			mod = ModeSingleChoice
			msg = umsg
			mit = make([]*menu.Item, 0)
			for _, opt := range opts {
				mit = append(mit, &menu.Item{
					Id:     opt.Value,
					Render: func() string { return opt.Label },
					OnActivate: func() {
						scv.Set(opt.Value)
						done <- struct{}{}
					},
				})
			}
			ign = false
			defer func() {
				mod = ModeString
				msg = ""
				ign = true
				mit = make([]*menu.Item, 0)
				mnu = nil
				scv.Set("")
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = scv.Get()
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
				bv.Set(false)
				mut.Unlock()
				go tik()
			}()
			go tik()
			<-done
			val = bv.Get()
			return
		},
		Text:                    func(msg string) (val string) { return txtps(msg, "", "") },
		TextWithPrefix:          func(msg string, pfx string) (val string) { return txtps(msg, pfx, "") },
		TextWithSuffix:          func(msg string, sfx string) (val string) { return txtps(msg, "", sfx) },
		TextWithPrefixAndSuffix: txtps,
		Update: func(ev events.Event) {
			switch mod {
			case ModeMultipleChoice:
				if pik == nil {
					id := uuid.New().String()
					pik = picker.New(id, msg, tik, thm, stores.New(id), fil, wdt, 3, pit, func(its []*picker.Item) {
						var vals []string
						for _, it := range its {
							vals = append(vals, it.Id)
						}
						mcv.Set(vals)
						done <- struct{}{}
					})
					if pik.Update != nil {
						pik.OnMount()
					}
				}
				if pik.Update != nil {
					pik.Update(ev)
				}
			case ModeSingleChoice:
				if mnu == nil {
					id := uuid.New().String()
					mnu = menu.New(id, msg, tik, thm, stores.New(id), fil, wdt, 3, mit)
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
					bv.Set(true)
					done <- struct{}{}
				case events.Is(ev, 'n'):
					bv.Set(false)
					done <- struct{}{}
				case events.Is(ev, keys.ArrowLeft...) ||
					events.Is(ev, keys.CtrlArrowLeft...) ||
					events.Is(ev, keys.ArrowRight...) ||
					events.Is(ev, keys.CtrlArrowRight...):
					bv.Set(!bv.Get())
				}
			case ModeString:
				switch true {
				case events.Is(ev, keys.Enter):
					done <- struct{}{}
				case events.Is(ev, keys.Escape):
					sv.Set("")
					done <- struct{}{}
				case events.Is(ev, keys.Backspace):
					if c := len(sv.Get()); c > 0 {
						sv.Set(sv.Get()[:c-1])
					}
				case events.Is(ev, keys.CtrlBackspace):
					if c := len(sv.Get()); c > 0 {
						var off int
						for i := c - 1; i >= 0; i-- {
							if ch := sv.Get()[i]; ch == ' ' {
								off = i
								break
							}

						}
						sv.Set(sv.Get()[:off])
					}
				case events.Is(ev, keys.MouseScrollDown...),
					events.Is(ev, keys.MouseScrollUp...):
					// Noop.
				default:
					sv.Set(text.Printable(sv.Get() + string(ev.Data)))
				}
			}
		},
		Render: func(ev events.Event) string {
			switch mod {
			case ModeMultipleChoice:
				return pik.Render(ev)
			case ModeSingleChoice:
				return mnu.Render(ev)
			case ModeBoolean:
				return draw.Confirm(draw.ConfirmOptions{
					Title:  msg,
					Theme:  thm,
					Width:  wdt,
					Filler: fil,
					Value:  bv.Get(),
				})
			case ModeString:
				return draw.TextInput(draw.TextInputOptions{
					Title:  msg,
					Theme:  thm,
					Width:  wdt,
					Filler: fil,
					Prefix: pfx,
					Suffix: sfx,
					Value:  sv.Get(),
				})
			}
			return ""
		},
	}
}
