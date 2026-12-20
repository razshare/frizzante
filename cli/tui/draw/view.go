package draw

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func View[T any](opt Options[T]) string {
	h := opt.Height
	lst := opt.List
	ttl := opt.Title
	pos := opt.Position
	rth := opt.RenderTopHint
	rit := opt.RenderItem
	rbh := opt.RenderBottomHint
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
	prev, setPrev := stores.Global[windows.Window[T]](fmt.Sprintf("views/component/previous/%s", ttl))
	if c := len(prev().Items); c == 0 {
		setPrev(windows.Window[T]{
			Items: lst.Items,
			End:   h,
		})
	} else {
		val := prev()
		val.Items = lst.Items
		val.End = h
		setPrev(val)
	}
	v := windows.New(prev(), pos, h)
	setPrev(*v)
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
