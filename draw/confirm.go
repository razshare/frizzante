package draw

import (
	"fmt"
	"strings"
)

func Confirm(opt ConfirmOptions) string {
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ttl := opt.Title
	val := opt.Value
	wdt := opt.Width
	fil := opt.Filler
	if rtt == nil {
		rtt = func(val string) string {
			return fmt.Sprintf(
				//"%s┌⌯➤ %s%s",
				//Color(thm.Secondary), val, Bleach,
				"%s│ %s%s%s ",
				Color(thm.Secondary), Bold, val, Bleach,
			)
		}
	}
	if rvl == nil {
		rvl = func(val bool) string {
			if val {
				return fmt.Sprintf(
					"%s ⛨ confirmation required %sY%s/%sn%s ",
					Color(thm.Hint),
					Color(thm.Secondary),
					Color(thm.Hint),
					Color(thm.UserInput),
					Bleach,
				)
			}
			return fmt.Sprintf(
				"%s ⛨ confirmation required %sy%s/%sN%s ",
				Color(thm.Hint),
				Color(thm.UserInput),
				Color(thm.Hint),
				Color(thm.Secondary),
				Bleach,
			)
		}
	}
	var bld strings.Builder
	bld.WriteString(MultilineSuffix(thm.Hint, fil, wdt, rtt(ttl)+rvl(val)))
	bld.WriteRune('\n')
	bld.WriteString(MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
		"%s│ %sarrows siwtch • enter submit%s ",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	)))
	bld.WriteRune('\n')
	return bld.String()
}
