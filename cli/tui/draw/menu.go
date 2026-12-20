package draw

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

func Menu(opt MenuOptions) string {
	h := opt.Height
	rhe := opt.RenderHeader
	rit := opt.RenderItem
	pos := opt.Position
	rth := opt.RenderTopHint
	rbh := opt.RenderBottomHint
	rft := opt.RenderFooter
	thm := opt.Theme
	its := opt.Items
	ttl := opt.Title
	src := opt.Search
	dsb := opt.Disabled
	prev := opt.Previous
	if h <= 0 {
		h = 5
	}
	if rhe == nil {
		rhe = func(val string) string {
			return fmt.Sprintf(
				"%s%s┌⛶➝ %s %s⁋/> %s%s%s\n",
				Bold, Color(thm.Secondary), ttl,
				Color(thm.Hint), Color(thm.UserInput), val, Bleach,
			)
		}
	}
	if rit == nil {
		rit = func(it MenuItem) (value string) {
			var p string
			if it.RenderValue == nil {
				it.RenderValue = func() string { return "" }
			}
			if it.Highlighted {
				if dsb {
					p = fmt.Sprintf("%s◈%s", Color(thm.UserInput), Bleach)
				} else {
					p = fmt.Sprintf("%s◈%s", Color(thm.Primary), Bleach)
				}
			} else {
				p = fmt.Sprintf("%s◇%s", Color(thm.UserInput), Bleach)
			}
			var cnt string
			if dsb {
				cnt = fmt.Sprintf("%s%s%s", Color(thm.UserInput), it.RenderValue(), Bleach)
			} else if it.Highlighted {
				cnt = fmt.Sprintf("%s%s%s", Color(thm.Primary), it.RenderValue(), Bleach)
			} else {
				cnt = fmt.Sprintf("%s%s%s", Color(thm.UserInput), it.RenderValue(), Bleach)
			}
			return fmt.Sprintf(
				"%s│%s %s %s\n",
				Color(thm.Secondary), Bleach, p, cnt,
			)
		}
	}
	if rth == nil {
		rth = func(_ string) string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(thm.Secondary),
				Color(thm.Hint),
				Bleach,
			)
		}
	}
	if rbh == nil {
		rbh = func(_ string) string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				Color(thm.Secondary),
				Color(thm.Hint),
				Bleach,
			)
		}
	}
	if rft == nil {
		rft = func(_ string) string {
			return fmt.Sprintf(
				"%s⩩ %s↑ up • ↓ down • enter submit • esc back%s\n",
				Color(thm.Secondary),
				Color(thm.Hint), Bleach,
			)
		}
	}
	var bld strings.Builder
	bld.WriteString(rhe(src))
	bld.WriteString(View(Options[MenuItem]{
		Previous:      prev,
		Position:      pos,
		Height:        h,
		List:          &lists.Async[MenuItem]{Items: its},
		RenderTopHint: func() string { return rth(src) },
		RenderItem: func(_, i int, it MenuItem) string {
			it.Highlighted = pos == i
			return rit(it)
		},
		RenderBottomHint: func() string { return rbh(src) },
	}))
	bld.WriteString(rft(src))
	return Fill(thm, strings.TrimSpace(bld.String()), ".")
}
