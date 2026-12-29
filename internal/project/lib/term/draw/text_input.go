package draw

import (
	"fmt"
	"strings"
)

func TextInput(opt TextInputOptions) string {
	rtt := opt.RenderTitle
	rvl := opt.RenderValue
	thm := opt.Theme
	ttl := opt.Title
	val := opt.Value
	wdt := opt.Width
	fil := opt.Filler
	pfx := opt.Prefix
	sfx := opt.Suffix
	if rtt == nil {
		rtt = func(val string) string {
			return fmt.Sprintf(
				"%s│ %s%s%s ",
				Color(thm.Secondary), Bold, val, Bleach,
			)
		}
	}
	if rvl == nil {
		rvl = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/> %s%s%s%s%s%s%s ",
				Color(thm.Secondary),
				Color(thm.Hint),
				pfx,
				Bleach,
				Color(thm.UserInput),
				value,
				Color(thm.Hint),
				sfx,
				Bleach,
			)
		}
	}
	var bld strings.Builder
	bld.WriteString(MultilineSuffix(thm.Hint, fil, wdt, rtt(ttl)))
	bld.WriteRune('\n')
	bld.WriteString(MultilineSuffix(thm.Hint, fil, wdt, rvl(val)))
	bld.WriteRune('\n')
	bld.WriteString(MultilineSuffix(thm.Hint, fil, wdt, fmt.Sprintf(
		"%s│ %sbackspace delete • enter submit%s\n",
		Color(thm.Secondary),
		Color(thm.Hint), Bleach,
	)))
	return bld.String()
}
