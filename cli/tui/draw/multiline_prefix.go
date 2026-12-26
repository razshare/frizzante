package draw

import (
	colors "image/color"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func MultilinePrefix(
	clr colors.RGBA,
	fil string,
	wdt int,
	cnt string,
) string {
	var bld strings.Builder
	for ln := range strings.SplitSeq(strings.TrimSuffix(cnt, "\n"), "\n") {
		if dlt := wdt - utf8.RuneCountInString(text.Printable(ln)); dlt > 0 {
			bld.WriteString(" ")
			bld.WriteString(Bleach)
			bld.WriteString(Color(clr))
			bld.WriteString(strings.Repeat(fil, dlt))
			bld.WriteString(Bleach)
		}
		bld.WriteString(ln)
		bld.WriteString("\n")
	}
	if !strings.HasSuffix(cnt, "\n") {
		return strings.TrimSuffix(bld.String(), "\n")
	}
	return bld.String()
}
