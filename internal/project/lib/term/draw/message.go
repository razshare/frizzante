package draw

import (
	"image/color"
	"strings"
)

func Message(
	lbg color.RGBA,
	lfg color.RGBA,
	fg color.RGBA,
	lbl string,
	txt string,
) string {
	const Spacer = " "
	var lbs = Background(lbg)
	var lcs = Color(lfg)
	var tc = Color(fg)
	lns := strings.Split(txt, "\n")
	wdt := len(lbl) + 2
	var bld strings.Builder
	for i, ln := range lns {
		if i == 0 {
			bld.WriteString(lbs)
			bld.WriteString(lcs)
			bld.WriteString(Bold)
			bld.WriteString(Spacer)
			bld.WriteString(lbl)
			bld.WriteString(Spacer)
			bld.WriteString(Bleach)
			bld.WriteString(Spacer)
			bld.WriteString(tc)
			bld.WriteString(ln)
			bld.WriteString(Bleach)
		} else {
			bld.WriteString("\n")
			bld.WriteString(lbs)
			bld.WriteString(strings.Repeat(Spacer, wdt))
			bld.WriteString(Bleach)
			bld.WriteString(Spacer)
			bld.WriteString(tc)
			bld.WriteString(ln)
			bld.WriteString(Bleach)
		}
	}
	return bld.String()
}
