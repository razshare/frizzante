package draw

import (
	"strings"
)

func List(opt ListOptions) string {
	rhe := opt.RenderHeader
	rit := opt.RenderItem
	rth := opt.RenderTopHint
	rbh := opt.RenderBottomHint
	rft := opt.RenderFooter
	its := opt.Items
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
		bld.WriteRune('\n')
	}
	if val := rth(); val != "" {
		bld.WriteString(val)
		bld.WriteRune('\n')
	}
	for _, it := range its {
		val := rit(it)
		bld.WriteString(val)
		bld.WriteRune('\n')
	}
	if val := rbh(); val != "" {
		bld.WriteString(val)
		bld.WriteRune('\n')
	}
	if val := rft(); val != "" {
		bld.WriteString(val)
		bld.WriteRune('\n')
	}
	cnt := strings.TrimSpace(bld.String())
	bld.Reset()
	for ln := range strings.SplitSeq(cnt, "\n") {
		bld.WriteString(ln)
		bld.WriteRune('\n')
	}
	return strings.TrimSpace(bld.String())
}
