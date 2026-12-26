package menu

import (
	"fmt"
	"strings"
	"uuid"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func New(
	tik events.Ticker,
	thm console.Theme,
	foc stores.Store[string],
	fil string,
	wdt int,
	hgt int,
	its []*Item,
) *Component {
	type View struct {
		Start int
		End   int
	}
	var v = View{End: hgt}
	var dsb bool
	var src string
	var pos int
	var fltrd []*Item
	var find = func(val string) (res []*Item) {
		for _, it := range its {
			if strings.Contains(it.Draw(), val) {
				res = append(res, it)
			}
		}
		return
	}
	return &Component{
		Id: uuid.New().String(),
		OnMount: func() {
			fltrd = append(fltrd, its...)
		},
		Update: func(ev events.Event) {
			if foc.Get() == "" {
				foc.Set("menu")
				go tik()
				return
			}
			dsb = foc.Get() != "menu"
			if c := len(its); c > 0 {
				pos %= c
			} else {
				pos = 0
			}
			if !dsb {
				switch true {
				case events.Is(ev, keys.Enter):
					for i, it := range fltrd {
						if i != pos {
							continue
						}
						src = ""
						fltrd = find(src)
						if it.OnActivate != nil {
							go it.OnActivate()
						}
						break
					}
				case events.Is(ev, keys.ArrowDown...):
					pos = (pos + 1) % len(fltrd)
				case events.Is(ev, keys.ArrowUp...):
					if pos <= 0 {
						pos = len(fltrd) - 1
					} else {
						pos = pos - 1
					}
				case events.Is(ev, keys.Backspace):
					if c := len(src); c > 0 {
						src = src[:c-1]
						fltrd = find(src)
						if len(fltrd) != len(its) {
							pos = 0
						}
					}
				case events.Is(ev, keys.CtrlBackspace):
					if c := len(src); c > 0 {
						var coff int
						for i := c - 1; i >= 0; i-- {
							if chr := src[i]; chr == ' ' {
								coff = i
								break
							}
						}
						src = src[:coff]
						fltrd = find(src)
						if len(fltrd) != len(its) {
							pos = 0
						}
					}
				default:
					if cnt := text.Printable(string(ev.Data)); cnt != "" {
						src += cnt
					}
					fltrd = find(src)
					if len(fltrd) != len(its) {
						pos = 0
					}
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
			if c := len(fltrd); v.End > c {
				v.End = c
				v.Start = v.End - hgt
			}
			if v.End < hgt {
				v.End = min(hgt, len(fltrd))
			}
			if v.Start < 0 {
				v.Start = 0
			}
			for i, it := range fltrd {
				it.Highlighted = i == pos
			}
			var lst []draw.ListItem
			for _, it := range fltrd[v.Start:v.End] {
				lst = append(lst, it.ListItem)
			}
			return draw.List(draw.ListOptions{
				Items: lst,
				RenderHeader: func() string {
					var val string
					if src == "" {
						val = fmt.Sprintf(" %stype to search", draw.Color(thm.Hint))
					} else {
						val = fmt.Sprintf(" %s%s", draw.Color(thm.UserInput), src)
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						//"%s%s┌⛶➝ menu %s⁋/>%s%s%s%s",
						"%s│ %smenu%s %s⁋/>%s%s ",
						draw.Color(thm.Secondary), draw.Bold, draw.Bleach, draw.Color(thm.Hint),
						val, draw.Bleach,
					))
				},
				RenderTopHint: func() string {
					if v.Start <= 0 {
						return ""
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↑ more above%s ",
						draw.Color(thm.Secondary),
						draw.Color(thm.Hint),
						draw.Bleach,
					))
				},
				RenderItem: func(it draw.ListItem) (value string) {
					var p string
					if it.Draw == nil {
						it.Draw = func() string { return "" }
					}
					if it.Highlighted {
						if dsb {
							p = fmt.Sprintf("%s◈%s", draw.Color(thm.UserInput), draw.Bleach)
						} else {
							p = fmt.Sprintf("%s◈%s", draw.Color(thm.Primary), draw.Bleach)
						}
					} else {
						p = fmt.Sprintf("%s◇%s", draw.Color(thm.UserInput), draw.Bleach)
					}
					var cnt string
					if dsb {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.UserInput), it.Draw(), draw.Bleach)
					} else if it.Highlighted {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.Primary), it.Draw(), draw.Bleach)
					} else {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.UserInput), it.Draw(), draw.Bleach)
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│%s %s %s ",
						draw.Color(thm.Secondary), draw.Bleach, p, cnt,
					))
				},
				RenderBottomHint: func() string {
					if v.End >= len(fltrd) {
						return ""
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↓ more below%s ",
						draw.Color(thm.Secondary),
						draw.Color(thm.Hint),
						draw.Bleach,
					))
				},
				RenderFooter: func() string {
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ %s↑ up • ↓ down • enter submit • esc back%s ",
						draw.Color(thm.Secondary),
						draw.Color(thm.Hint), draw.Bleach,
					))
				},
			})
		},
	}
}
