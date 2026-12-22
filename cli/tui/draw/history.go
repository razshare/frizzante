package draw

import (
	"fmt"
	colors "image/color"
	"strings"
)

func History(opt HistoryOptions) string {
	ttl := opt.Title
	thm := opt.Theme
	hgt := opt.Height
	dsb := opt.Disabled
	ptr := opt.Pointer
	pos := opt.Position
	lns := opt.Lines
	prev := opt.Previous
	var bld strings.Builder
	bld.WriteString(Color(thm.Info))
	bld.WriteString(Bold)
	bld.WriteString(fmt.Sprintf("┌⏱ %s\n", ttl))
	bld.WriteString(Bleach)
	bld.WriteString(Color(thm.Info))
	var con strings.Builder
	bld.WriteString(View(Options[HistoryItemLine]{
		Previous: prev,
		Position: pos,
		Height:   hgt,
		List:     lns,
		RenderTopHint: func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(thm.Info),
				Color(thm.Hint),
				Bleach,
			)
		},
		RenderItem: func(c, i int, ln HistoryItemLine) string {
			con.Reset()
			var pnt string
			if hlght := pos == i; hlght {
				var clr colors.RGBA
				if dsb {
					clr = thm.Hint
				} else {
					clr = thm.Info
				}
				pnt = fmt.Sprintf(
					"%s%s%s",
					Color(clr), ptr, Bleach,
				)
			} else {
				pnt = " "
			}
			con.WriteString(fmt.Sprintf(
				"%s│%s%s%s%s\n",
				Color(thm.Info), pnt, Bleach, ln.Value, Bleach,
			))
			return con.String()
		},
		RenderBottomHint: func() string {
			return fmt.Sprintf(
				"%s│ %s↓ more below%s\n",
				Color(thm.Info),
				Color(thm.Hint),
				Bleach,
			)
		},
	}))
	bld.WriteString(fmt.Sprintf(
		"%s⩩ %s↑ up • ↓ down • enter back • esc back%s\n",
		Color(thm.Info),
		Color(thm.Hint), Bleach,
	))
	return bld.String()
}
