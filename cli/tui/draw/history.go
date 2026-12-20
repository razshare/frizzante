package draw

import (
	"fmt"
	colors "image/color"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

func History(opt HistoryOptions) string {
	title := opt.Title
	thm := opt.Theme
	h := opt.Height
	dsb := opt.Disabled
	ptr := opt.Pointer
	pos := opt.Position
	lns := opt.Lines
	prev := opt.Previous
	var bld strings.Builder
	bld.WriteString(Color(thm.Info))
	bld.WriteString(Bold)
	bld.WriteString(fmt.Sprintf("┌⏱ %s\n", title))
	bld.WriteString(Bleach)
	bld.WriteString(Color(thm.Info))
	var con strings.Builder
	bld.WriteString(View(Options[HistoryItemLine]{
		Previous: prev,
		Position: pos,
		Height:   h,
		List:     &lists.Async[HistoryItemLine]{Items: lns},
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
			var p string
			if hlght := pos == i; hlght {
				var clr colors.RGBA
				if dsb {
					clr = thm.Hint
				} else {
					clr = thm.Info
				}
				p = fmt.Sprintf(
					"%s%s%s",
					Color(clr), ptr, Bleach,
				)
			} else {
				p = " "
			}
			con.WriteString(fmt.Sprintf(
				"%s│%s%s%s%s\n",
				Color(thm.Info), p, Bleach, ln.Value, Bleach,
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
	return Fill(thm, strings.TrimSpace(bld.String()), ".")
}
