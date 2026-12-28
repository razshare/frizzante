package history

import (
	"fmt"
	colors "image/color"
	"strings"
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/animations"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
)

func New(
	id string,
	ttl string,
	tik events.Ticker,
	thm console.Theme,
	foc stores.Store[string],
	fil string,
	wdt int,
	hgt int,
) *Component {
	type View struct {
		Start int
		End   int
	}
	var pos int
	var its []*Item
	var mut sync.Mutex
	var v = View{End: hgt}
	dlt := 15
	var scs console.Success = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range text.WrapIntoLines(true, wdt-dlt, strings.ReplaceAll(msg, "\t", "  ")) {
			its = append(its, &Item{Id: uuid.NewV4().String(), Render: func() string { return draw.Success(thm, val) }})
		}
		go tik()
	}
	var fai console.Failure = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range text.WrapIntoLines(true, wdt-dlt, strings.ReplaceAll(msg, "\t", "  ")) {
			its = append(its, &Item{Id: uuid.NewV4().String(), Render: func() string { return draw.Failure(thm, val) }})
		}
		go tik()
	}
	var war console.Warning = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range text.WrapIntoLines(true, wdt-dlt, strings.ReplaceAll(msg, "\t", "  ")) {
			its = append(its, &Item{Id: uuid.NewV4().String(), Render: func() string { return draw.Warning(thm, val) }})
		}
		go tik()
	}
	var tip console.Tip = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range text.WrapIntoLines(true, wdt-dlt, strings.ReplaceAll(msg, "\t", "  ")) {
			its = append(its, &Item{Id: uuid.NewV4().String(), Render: func() string { return draw.Tip(thm, val) }})
		}
		go tik()
	}
	var inf console.Info = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range text.WrapIntoLines(true, wdt-dlt, strings.ReplaceAll(msg, "\t", "  ")) {
			its = append(its, &Item{Id: uuid.NewV4().String(), Render: func() string { return draw.Info(thm, val) }})
		}
		go tik()
	}
	var find = func(id string) Item {
		for _, it := range its {
			if id == it.Id {
				return *it
			}
		}
		return Item{}
	}
	return &Component{
		Id:      id,
		Failure: fai,
		Success: scs,
		Info:    inf,
		Tip:     tip,
		Warning: war,
		Ignore:  func() bool { return len(its) == 0 },
		Focus:   func() { foc.Set("history") },
		Blur:    func() { foc.Set("") },
		Update: func(ev events.Event) {
			if foc.Get() != id {
				pos = len(its) - 1
				return
			}
			if c := len(its); c > 0 {
				pos %= c
			} else {
				pos = 0
			}
			switch true {
			case events.Is(ev, keys.Escape),
				events.Is(ev, keys.Enter):
				foc.Set("")
				go tik()
			case events.Is(ev, keys.ArrowDown...):
				pos = (pos + 1) % len(its)
			case events.Is(ev, keys.ArrowUp...):
				if pos <= 0 {
					pos = len(its) - 1
				} else {
					pos = pos - 1
				}
			}
		},
		Render: func(ev events.Event) string {
			if pos >= v.End {
				v.Start = pos + 1 - hgt
				v.End = pos + 1
			} else if pos < v.Start {
				v.Start = pos
				v.End = pos + hgt
			}
			if c := len(its); v.End > c {
				v.End = c
				v.Start = v.End - hgt
			}
			if v.End < hgt {
				v.End = min(hgt, len(its))
			}
			if v.Start < 0 {
				v.Start = 0
			}
			for i, it := range its {
				it.Highlighted = i == pos
			}
			var dsb = foc.Get() != id
			var ptr string
			if dsb {
				ptr = "▶"
			} else {
				ptr = animations.Frame("pointer", tik)
				//ptr = "▶"
			}
			var lst []draw.ListItem
			for _, it := range its[v.Start:v.End] {
				lst = append(lst, it.ListItem)
			}
			return draw.List(draw.ListOptions{
				Items: lst,
				RenderHeader: func() string {
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│%s ⴵ %s%s ",
						draw.Color(thm.Info), draw.Bold, ttl, draw.Bleach,
					))
				},
				RenderTopHint: func() string {
					if v.Start <= 0 {
						return ""
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↑ more above%s ",
						draw.Color(thm.Info), draw.Color(thm.Hint), draw.Bleach,
					))
				},
				RenderItem: func(it draw.ListItem) (value string) {
					var pnt string
					if find(it.Id).Highlighted {
						var clr colors.RGBA
						if dsb {
							clr = thm.Hint
						} else {
							clr = thm.Info
						}
						pnt = fmt.Sprintf(
							"%s%s%s",
							draw.Color(clr), ptr, draw.Bleach,
						)
					} else {
						pnt = " "
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s %s%s%s ",
						draw.Color(thm.Info), pnt, draw.Bleach, it.Render(), draw.Bleach,
					))
				},
				RenderBottomHint: func() string {
					if v.End >= len(its) {
						return ""
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↓ more below%s ",
						draw.Color(thm.Info), draw.Color(thm.Hint), draw.Bleach,
					))
				},
				RenderFooter: func() string {
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↑ up • ↓ down • esc/enter back to menu%s ",
						draw.Color(thm.Info), draw.Color(thm.Hint), draw.Bleach,
					))
				},
			})
		},
	}
}
