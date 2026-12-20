package draw

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/windows"
)

func View[T any](opt Options[T]) string {
	h := opt.Height
	its, rits := opt.List.Acquire()
	defer rits()
	pos := opt.Position
	rth := opt.RenderTopHint
	rit := opt.RenderItem
	rbh := opt.RenderBottomHint
	prev, rprev := opt.Previous.Acquire()
	defer rprev()
	if rth == nil {
		rth = func() string {
			return ""
		}
	}
	if rit == nil {
		rit = func(c, i int, it T) string {
			return ""
		}
	}
	if rbh == nil {
		rbh = func() string {
			return ""
		}
	}
	//if c := len(prev.Items); c == 0 {
	//	*prev = windows.Window[T]{
	//		Items: *its,
	//		End:   h,
	//	}
	//}
	count := len(*its)
	cur := windows.New(*its, pos, h)
	if pos >= (*prev).Start && pos < (*prev).End {
		cur.Start = (*prev).Start
		pcount := len((*prev).Items)
		if count < pcount {
			cur.End = min((*prev).End, count)
		} else if count == pcount {
			cur.End = (*prev).End
		} else {
			cur.End = max((*prev).End, h) % count
		}
	}
	*prev = *cur
	var bld strings.Builder
	if mor := cur.Start > 0; mor {
		bld.WriteString(rth())
	}
	vits := cur.Items[cur.Start:cur.End]
	rc := cur.Start + len(vits)
	for i, it := range vits {
		ri := cur.Start + i
		cnt := rit(rc, ri, it)
		bld.WriteString(cnt)
	}
	if mor := cur.End < count; mor {
		bld.WriteString(rbh())
	}
	return bld.String()
}
