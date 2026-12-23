package draw

import (
	"fmt"
	"strings"
)

func Input(opt InputOptions) string {
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ttl := opt.Title
	val := opt.Value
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
	var bld strings.Builder
	bld.WriteString(rtt(ttl))
	bld.WriteString(rvl(val))
	bld.WriteString(fmt.Sprintf(
		"%s⩩ %sbackspace delete • enter submit%s\n",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	))
	return Fill(thm, ".", strings.TrimSpace(bld.String()))
}
