package draw

import (
	"fmt"
	colors "image/color"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func History(opts HistoryOptions) string {
	dac := opts.OnDeactivate
	id := opts.Title
	ev := opts.Event
	thm := opts.Theme
	h := opts.Height
	dsb := opts.Disabled
	ptr := opts.Pointer
	if dac == nil {
		dac = func() {
			// Noop.
		}
	}
	type Item struct {
		Height int
		Lines  []string
	}
	type ItemLine struct {
		Item  *Item
		Value string
	}
	var its []Item
	var lns []ItemLine
	for _, sct := range opts.Items {
		if trm := strings.TrimSpace(Printable(sct)); trm == "" {
			continue
		}
		var it Item
		for val := range strings.SplitSeq(sct, "\n") {
			it.Height++
			ln := ItemLine{Item: &it, Value: val}
			it.Lines = append(it.Lines, val)
			lns = append(lns, ln)
		}
		its = append(its, it)
	}
	clns := len(lns)
	crn, setCrn := stores.Global[int]("history/current")
	if !dsb {
		switch true {
		case events.Is(ev, keys.Escape),
			events.Is(ev, keys.Enter):
			go dac()

		case events.Is(ev, keys.ArrowDown...):
			setCrn((crn() + 1) % clns)
		case events.Is(ev, keys.ArrowUp...):
			if setCrn(crn() - 1); crn() < 0 {
				setCrn(clns - 1)
			}
		}
	} else {
		setCrn(clns - 1)
	}
	var bld strings.Builder
	bld.WriteString(Color(thm.Info))
	bld.WriteString(Bold)
	bld.WriteString(fmt.Sprintf("┌⏱ %s\n", id))
	bld.WriteString(Bleach)
	bld.WriteString(Color(thm.Info))
	var cnt strings.Builder
	bld.WriteString(View(Options[ItemLine]{
		Title:    opts.Title,
		Position: crn(),
		Height:   h,
		List:     &lists.Async[ItemLine]{Items: lns},
		RenderTopHint: func() string {
			return fmt.Sprintf(
				"%s│ %s↑ more above%s\n",
				Color(thm.Info),
				Color(thm.Hint),
				Bleach,
			)
		},
		RenderItem: func(c, i int, ln ItemLine) string {
			cnt.Reset()
			var p string
			if hlght := crn() == i; hlght {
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
			cnt.WriteString(fmt.Sprintf(
				"%s│%s%s%s%s\n",
				Color(thm.Info), p, Bleach, ln.Value, Bleach,
			))
			return cnt.String()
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
