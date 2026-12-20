package draw

import (
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/windows"
)

func View[T any](opt Options[T]) string {
	h := opt.Height
	lst := opt.List
	pos := opt.Position
	rth := opt.RenderTopHint
	rit := opt.RenderItem
	rbh := opt.RenderBottomHint
	prev := opt.Previous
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
	lst.Mutex.Lock()
	defer lst.Mutex.Unlock()
	if c := len(prev.Get().Items); c == 0 {
		prev.Set(windows.Window[T]{
			Items: lst.Items,
			End:   h,
		})
	} else {
		val := prev.Get()
		val.Items = lst.Items
		prev.Set(val)
	}
	v := windows.New(prev.Get(), pos, h)
	prev.Set(*v)
	c := len(lst.Items)
	var bld strings.Builder
	if mor := v.Start > 0; mor {
		bld.WriteString(rth())
	}
	w := v.Items[v.Start:v.End]
	rc := v.Start + len(w)
	for i, it := range w {
		ri := v.Start + i
		cnt := rit(rc, ri, it)
		bld.WriteString(cnt)
	}
	if mor := v.End < c; mor {
		bld.WriteString(rbh())
	}
	return bld.String()
}
