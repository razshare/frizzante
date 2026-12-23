package draw

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func List(opt ListOptions) string {
	wdt := opt.Width
	hgt := opt.Height
	rhe := opt.RenderHeader
	rit := opt.RenderItem
	rth := opt.RenderTopHint
	rbh := opt.RenderBottomHint
	rft := opt.RenderFooter
	thm := opt.Theme
	its := opt.Items
	if wdt <= 0 {
		wdt = 20
	}
	if hgt <= 0 {
		hgt = 5
	}
	if rhe == nil {
		rhe = func() string {
			return ""
		}
	}
	if rit == nil {
		rit = func(it ListItem) (value string) {
			return ""
		}
	}
	if rth == nil {
		rth = func() string {
			return ""
		}
	}
	if rbh == nil {
		rbh = func() string {
			return ""
		}
	}
	if rft == nil {
		rft = func() string {
			return ""
		}
	}
	var bld strings.Builder
	if val := rhe(); val != "" {
		bld.WriteString(val)
	}
	if val := rth(); val != "" {
		bld.WriteString(val)
	}
	for _, it := range its {
		cnt := rit(it)
		bld.WriteString(cnt)
	}
	if val := rbh(); val != "" {
		bld.WriteString(val)
	}
	if val := rft(); val != "" {
		bld.WriteString(val)
	}
	const Filler = "."
	cnt := strings.TrimSpace(bld.String())
	bld.Reset()
	for ln := range strings.SplitSeq(cnt, "\n") {
		bld.WriteString(ln)
		if dlt := wdt - utf8.RuneCountInString(text.Printable(ln)); dlt > 0 {
			bld.WriteString(Color(thm.Hint))
			bld.WriteString(strings.Repeat(Filler, dlt))
			bld.WriteString(Bleach)
		}
		bld.WriteString("\n")
	}
	return Fill(thm, Filler, strings.TrimSpace(bld.String()))
}
