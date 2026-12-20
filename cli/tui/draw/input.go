package draw

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Input(opt InputOptions) string {
	rac := opt.OnActivate
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ev := opt.Event
	ttl := opt.Title
	if rac == nil {
		rac = func(val string) {
			// Noop.
		}
	}
	if rtt == nil {
		rtt = func(val string) string {
			return fmt.Sprintf(
				"%s┌⌯➤ %s%s\n",
				Color(thm.Secondary), val, Bleach,
			)
		}
	}
	if rvl == nil {
		rvl = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				Color(thm.Secondary),
				Color(thm.Hint),
				Bleach,
				Color(thm.UserInput), value,
			)
		}
	}
	val, setVal := stores.Global[string](fmt.Sprintf("input/%s/value", ttl))
	var bld strings.Builder
	switch true {
	case events.Is(ev, keys.Enter):
		cpt := val()
		setVal("")
		go rac(cpt)
	case events.Is(ev, keys.Escape):
		setVal("")
		go rac("")
	case events.Is(ev, keys.Backspace):
		if c := len(val()); c > 0 {
			setVal(val()[:c-1])
		}
	case events.Is(ev, keys.CtrlBackspace):
		if c := len(val()); c > 0 {
			var off int
			for i := c - 1; i >= 0; i-- {
				if ch := val()[i]; ch == ' ' {
					off = i
					break
				}

			}
			setVal(val()[:off])
		}
	default:
		setVal(Printable(val() + string(ev.Data)))
	}
	bld.WriteString(rtt(ttl))
	bld.WriteString(rvl(val()))
	bld.WriteString(fmt.Sprintf(
		"%s⩩ %sbackspace delete • enter submit%s\n",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	))
	return Fill(thm, strings.TrimSpace(bld.String()), ".")
}
