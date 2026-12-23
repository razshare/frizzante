package history

import (
	"fmt"
	colors "image/color"
	"strings"
	"sync"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func New(
	tik events.Ticker,
	thm console.Theme,
	foc stores.Store[string],
	wdt int,
	hgt int,
) *Component {
	type View struct {
		Start int
		End   int
	}
	var pos int
	var v = View{End: hgt}
	var mut sync.Mutex
	var its []*Item
	var scs console.Success = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-13, msg) {
			its = append(its, &Item{Draw: func() string { return draw.Success(thm, val) }})
		}
		go tik()
	}
	var fai console.Failure = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-13, msg) {
			its = append(its, &Item{Draw: func() string { return draw.Failure(thm, val) }})
		}
		go tik()
	}
	var war console.Warning = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-12, msg) {
			its = append(its, &Item{Draw: func() string { return draw.Warning(thm, val) }})
		}
		go tik()
	}
	var tip console.Tip = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-8, msg) {
			its = append(its, &Item{Draw: func() string { return draw.Tip(thm, val) }})
		}
		go tik()
	}
	var inf console.Info = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-10, msg) {
			its = append(its, &Item{Draw: func() string { return draw.Info(thm, val) }})
		}
		go tik()
	}
	var cmsg console.Message = func(msg string) {
		mut.Lock()
		defer mut.Unlock()
		for _, val := range draw.WrapIntoLines(false, wdt-3, msg) {
			its = append(its, &Item{Draw: func() string { return val }})
		}
		go tik()
	}
	return &Component{
		Id:      uuid.New().String(),
		Failure: fai,
		Success: scs,
		Info:    inf,
		Tip:     tip,
		Warning: war,
		Message: cmsg,
		Exclude: func() bool { return len(its) == 0 },
		Update: func(ev events.Event) {
			if foc.Get() != "history" {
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
		Draw: func(ev events.Event) string {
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
			var dsb = foc.Get() != "history"
			var ptr string
			if dsb {
				ptr = "▶"
			} else {
				ptr = animations.Frame("pointer", tik)
			}
			var lst []draw.ListItem
			for _, it := range its[v.Start:v.End] {
				lst = append(lst, it.ListItem)
			}
			return draw.List(draw.ListOptions{
				Theme:  thm,
				Items:  lst,
				Height: hgt,
				Width:  wdt,
				RenderHeader: func() string {
					return fmt.Sprintf(
						"%s%s┌⏱➝ history %s\n",
						draw.Bold, draw.Color(thm.Info), draw.Bleach,
					)
				},
				RenderTopHint: func() string {
					if v.Start <= 0 {
						return ""
					}
					return fmt.Sprintf(
						"%s│ %s↑ more above%s\n",
						draw.Color(thm.Info),
						draw.Color(thm.Hint),
						draw.Bleach,
					)
				},
				RenderItem: func(it draw.ListItem) (value string) {
					var bld strings.Builder
					bld.Reset()
					var pnt string
					if it.Highlighted {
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
					bld.WriteString(fmt.Sprintf(
						"%s│%s%s%s%s\n",
						draw.Color(thm.Info), pnt, draw.Bleach, it.Draw(), draw.Bleach,
					))
					return bld.String()
				},
				RenderBottomHint: func() string {
					if v.End >= len(its) {
						return ""
					}
					return fmt.Sprintf(
						"%s│ %s↓ more below%s\n",
						draw.Color(thm.Info),
						draw.Color(thm.Hint),
						draw.Bleach,
					)
				},
				RenderFooter: func() string {
					return fmt.Sprintf(
						"%s⩩ %s↑ up • ↓ down • enter submit • esc back%s\n",
						draw.Color(thm.Info),
						draw.Color(thm.Hint), draw.Bleach,
					)
				},
			})
		},
	}
}
