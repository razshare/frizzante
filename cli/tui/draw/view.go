package draw

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/windows"
)

func View[T any](opt Options[T]) string {
	hgt := opt.Height
	its := opt.List
	var count int
	if count = len(its); count == 0 {
		return ""
	}
	pos := opt.Position
	rth := opt.RenderTopHint
	rit := opt.RenderItem
	rbh := opt.RenderBottomHint
	prev, setPrev, rlsPrev := opt.Previous.Acquire()
	defer rlsPrev()
	defer func() { setPrev(prev) }()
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
	cur := windows.New(its, pos, hgt)
	if pos >= prev.Start && pos < prev.End {
		cur.Start = prev.Start
		pcount := len(prev.Items)
		if count < pcount {
			cur.End = min(prev.End, count)
		} else if count == pcount {
			cur.End = prev.End
		} else {
			cur.End = max(prev.End, hgt)
			if count > 0 {
				cur.End %= count
			} else {
				cur.End = 0
			}
		}
	}
	if cur.End > 0 {
		cur.Start %= cur.End
	} else {
		cur.Start = 0
	}
	prev = *cur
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
	if more := cur.End < count; more {
		bld.WriteString(rbh())
	}
	return bld.String()
}
