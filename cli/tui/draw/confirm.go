package draw

import (
	"fmt"
	"strings"
)

func Confirm(opt ConfirmOptions) string {
	//rac := opt.OnActivate
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ttl := opt.Title
	val := opt.Value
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
	var bld strings.Builder
	bld.WriteString(rtt(ttl))
	bld.WriteString(rvl(val))
	bld.WriteString(fmt.Sprintf(
		"%s⩩ %sarrows siwtch • enter submit%s\n",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	))
	return Fill(thm, strings.TrimSpace(bld.String()), "")
}
