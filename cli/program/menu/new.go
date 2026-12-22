package menu

import (
	"strings"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func New(
	thm console.Theme,
	foc stores.Store[string],
	its []Item,
) *Component {
	var id = uuid.New().String()
	var prev = stores.New(windows.Window[draw.MenuItem]{})
	var dsb = stores.New(false)
	var val = stores.New("")
	var pos = stores.New(0)
	var fltrd = stores.New(make([]Item, 0))
	var src = func(val string) {
		var tmp []Item
		for _, it := range its {
			if strings.Contains(it.Draw(), val) {
				tmp = append(tmp, it)
			}
		}
		if len(tmp) != len(its) {
			pos.Set(0)
		}
		fltrd.Set(tmp)
	}
	return &Component{
		Id:      id,
		OnMount: func() { fltrd.Set(its) },
		Update: func(ev events.Event) {
			dsb.Set(foc.Get() != "menu" && foc.Get() != "")
			if count := len(its); count > 0 {
				pos.Set(pos.Get() % count)
			} else {
				pos.Set(0)
			}
			if !dsb.Get() {
				switch true {
				case events.Is(ev, keys.Enter):
					pval := pos.Get()
					for i, it := range fltrd.Get() {
						if i != pval {
							continue
						}
						val.Set("")
						src("")
						if it.OnActivate != nil {
							go it.OnActivate()
						}
						break
					}
				case events.Is(ev, keys.ArrowDown...):
					pos.Set((pos.Get() + 1) % len(fltrd.Get()))
				case events.Is(ev, keys.ArrowUp...):
					if pos.Get() <= 0 {
						pos.Set(len(fltrd.Get()) - 1)
					} else {
						pos.Set(pos.Get() - 1)
					}
				case events.Is(ev, keys.Backspace):
					pval, setPval, rlsPval := val.Acquire()
					if count := len(pval); count > 0 {
						pval = pval[:count-1]
						src(pval)
					}
					setPval(pval)
					rlsPval()
				case events.Is(ev, keys.CtrlBackspace):
					pval, setPval, rlsPval := val.Acquire()
					if count := len(pval); count > 0 {
						var cutoff int
						for index := count - 1; index >= 0; index-- {
							if character := pval[index]; character == ' ' {
								cutoff = index
								break
							}
						}
						pval = pval[:cutoff]
						src(pval)
					}
					setPval(pval)
					rlsPval()
				default:
					if content := text.Printable(string(ev.Data)); content != "" {
						val.Set(val.Get() + content)
						src(val.Get())
					}
				}
			}
		},
		Draw: func(ev events.Event) string {
			var xfltrd []draw.MenuItem
			for _, it := range fltrd.Get() {
				xfltrd = append(xfltrd, it.MenuItem)
			}
			return draw.Fill(thm, ".", -1, strings.TrimSpace(draw.Menu(draw.MenuOptions{
				Title:    "menu",
				Theme:    thm,
				Disabled: dsb.Get(),
				Items:    xfltrd,
				Search:   val.Get(),
				Position: pos.Get(),
				Previous: prev,
			})))
		},
	}
}
