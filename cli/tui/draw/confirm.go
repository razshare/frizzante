package draw

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Confirm(opt ConfirmOptions) string {
	rac := opt.OnActivate
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ev := opt.Event
	ovr := opt.Overflow
	ttl := opt.Title
	if rac == nil {
		rac = func(val bool) {
			// Noop.
		}
	}
	if rtt == nil {
		rtt = func(val string) string {
			return fmt.Sprintf(
				"%s┌⌯➤ %s%s",
				Color(thm.Secondary), val, Bleach,
			)
		}
	}
	if rvl == nil {
		rvl = func(val bool) string {
			if val {
				return fmt.Sprintf(
					"%s ⛨ confirmation required %sY%s/%sn%s\n",
					Color(thm.Hint),
					Color(thm.Secondary),
					Color(thm.Hint),
					Color(thm.UserInput),
					Bleach,
				)
			}
			return fmt.Sprintf(
				"%s ⛨ confirmation required %sy%s/%sN%s\n",
				Color(thm.Hint),
				Color(thm.UserInput),
				Color(thm.Hint),
				Color(thm.Secondary),
				Bleach,
			)
		}
	}
	val, setVal := stores.Global[bool](fmt.Sprintf("confirm/%s/value", ttl))
	var bld strings.Builder
	switch true {
	case events.Is(ev, keys.Enter):
		cpt := val()
		go rac(cpt)
		setVal(false)
	case events.Is(ev, 'y'):
		go rac(true)
		setVal(false)
	case events.Is(ev, 'n'):
		go rac(false)
		setVal(false)
	case events.Is(ev, keys.ArrowLeft...) ||
		events.Is(ev, keys.CtrlArrowLeft...):
		if ovr {
			setVal(!val())
		} else {
			setVal(true)
		}
	case events.Is(ev, keys.ArrowRight...) ||
		events.Is(ev, keys.CtrlArrowRight...):
		if ovr {
			setVal(!val())
		} else {
			setVal(false)
		}
	}
	bld.WriteString(rtt(ttl))
	bld.WriteString(rvl(val()))
	bld.WriteString(fmt.Sprintf(
		"%s⩩ %sarrows siwtch • enter submit%s\n",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	))
	return Fill(thm, strings.TrimSpace(bld.String()), "")
}
