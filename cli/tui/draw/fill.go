package draw

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func Fill(thm console.Theme, fil string, wdt int, cnt string) string {
	type Line struct {
		Width int
		Value string
	}
	auto := wdt < 0
	var lns []Line
	for val := range strings.SplitSeq(cnt, "\n") {
		ln := Line{Width: utf8.RuneCountInString(text.Printable(val)), Value: val}
		if auto {
			wdt = max(wdt, ln.Width)
		}
		lns = append(lns, ln)
	}
	var bld strings.Builder
	for _, ln := range lns {
		dlt := wdt - ln.Width
		bld.WriteString(ln.Value)
		if dlt > 0 {
			bld.WriteString(Color(thm.Hint))
			bld.WriteString(strings.Repeat(fil, dlt))
			bld.WriteString(Bleach)
		}
		bld.WriteString("\n")
	}
	return bld.String()
}
