package picker

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
)

func New(
	id string,
	ttl string,
	_ events.Ticker,
	thm console.Theme,
	foc stores.Store[string],
	fil string,
	wdt int,
	hgt int,
	its []*Item,
	done func([]*Item),
) *Component {
	type View struct {
		Start int
		End   int
	}
	var v = View{End: hgt}
	var dsb bool
	var srv string
	var pos int
	var flt []*Item
	var src = func(val string) (res []*Item) {
		for _, it := range its {
			if strings.Contains(it.Render(), val) {
				res = append(res, it)
			}
		}
		return
	}
	var find = func(id string) Item {
		for _, it := range flt {
			if id == it.Id {
				return *it
			}
		}
		return Item{}
	}
	return &Component{
		Id:      id,
		OnMount: func() { flt = append(flt, its...) },
		Update: func(ev events.Event) {
			defer func() { dsb = foc.Get() != id }()
			if c := len(its); c > 0 {
				pos %= c
			} else {
				pos = 0
			}
			if !dsb {
				switch true {
				case events.Is(ev, keys.Spacebar):
					for i, it := range flt {
						if i != pos {
							continue
						}
						it.Selected = !it.Selected
						break
					}
				case events.Is(ev, keys.Enter):
					var vals []*Item
					for _, it := range its {
						if !it.Selected {
							continue
						}
						vals = append(vals, it)
					}
					go done(vals)
				case events.Is(ev, keys.ArrowDown...):
					pos = (pos + 1) % len(flt)
				case events.Is(ev, keys.ArrowUp...):
					if pos <= 0 {
						pos = len(flt) - 1
					} else {
						pos = pos - 1
					}
				case events.Is(ev, keys.Backspace):
					if c := len(srv); c > 0 {
						srv = srv[:c-1]
						flt = src(srv)
						if len(flt) != len(its) {
							pos = 0
						}
					}
				case events.Is(ev, keys.CtrlBackspace):
					if c := len(srv); c > 0 {
						var coff int
						for i := c - 1; i >= 0; i-- {
							if chr := srv[i]; chr == ' ' {
								coff = i
								break
							}
						}
						srv = srv[:coff]
						flt = src(srv)
						if len(flt) != len(its) {
							pos = 0
						}
					}
				default:
					if cnt := text.Printable(string(ev.Data)); cnt != "" {
						srv += cnt
					}
					flt = src(srv)
					if len(flt) != len(its) {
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
			if c := len(flt); v.End > c {
				v.End = c
				v.Start = v.End - hgt
			}
			if v.End < hgt {
				v.End = min(hgt, len(flt))
			}
			if v.Start < 0 {
				v.Start = 0
			}
			for i, it := range flt {
				it.Highlighted = i == pos
			}
			var lst []draw.ListItem
			for _, it := range flt[v.Start:v.End] {
				lst = append(lst, it.ListItem)
			}
			return draw.List(draw.ListOptions{
				Items: lst,
				RenderHeader: func() string {
					var val string
					if val == "" {
						val = fmt.Sprintf(" %stype to search", draw.Color(thm.Hint))
					} else {
						val = fmt.Sprintf(" %s%s", draw.Color(thm.UserInput), val)
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│ ⛶→%s %s%s %s⁋/>%s%s ",
						draw.Color(thm.Secondary), draw.Bold, ttl, draw.Bleach, draw.Color(thm.Hint),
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
					if it.Render == nil {
						it.Render = func() string { return "" }
					}
					if find(it.Id).Selected {
						if dsb {
							p = fmt.Sprintf("%s◼%s", draw.Color(thm.UserInput), draw.Bleach)
						} else {
							p = fmt.Sprintf("%s◼%s", draw.Color(thm.Primary), draw.Bleach)
						}
					} else if find(it.Id).Highlighted {
						if dsb {
							p = fmt.Sprintf("%s◻%s", draw.Color(thm.UserInput), draw.Bleach)
						} else {
							p = fmt.Sprintf("%s◻%s", draw.Color(thm.Primary), draw.Bleach)
						}
					} else {
						p = fmt.Sprintf("%s◻%s", draw.Color(thm.UserInput), draw.Bleach)
					}
					var cnt string
					if dsb {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.UserInput), it.Render(), draw.Bleach)
					} else if find(it.Id).Highlighted {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.Primary), it.Render(), draw.Bleach)
					} else {
						cnt = fmt.Sprintf("%s%s%s", draw.Color(thm.UserInput), it.Render(), draw.Bleach)
					}
					return draw.MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
						"%s│%s %s %s ",
						draw.Color(thm.Secondary), draw.Bleach, p, cnt,
					))
				},
				RenderBottomHint: func() string {
					if v.End >= len(flt) {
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
