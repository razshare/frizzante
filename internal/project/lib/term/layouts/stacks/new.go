package stacks

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/text"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/workspaces"
)

func New() *Stack {
	trk := make(map[string]bool)
	var jus = func(scr *workspaces.Workspace, ev events.Event, com *components.Component) string {
		type Line struct {
			Width int
			Value string
		}
		if com.Update != nil {
			com.Update(ev)
		}
		var org string
		if com.Render != nil {
			org = com.Render(ev)
		}
		var cw int
		var lns []Line
		for val := range strings.SplitSeq(org, "\n") {
			ln := Line{
				Width: utf8.RuneCountInString(text.Printable(val)),
				Value: val,
			}
			cw = max(cw, ln.Width)
			lns = append(lns, ln)
		}
		const HorizontalSpacer = " "
		var bld strings.Builder
		scr.Mutex.Lock()
		scw := scr.Width
		scr.Mutex.Unlock()
		for _, ln := range lns {
			dlt := scw - cw
			var fil string
			if dlt > 0 {
				fil = strings.Repeat(HorizontalSpacer, int(math.Floor(float64(dlt/2))))
				bld.WriteString(fil)
			}
			bld.WriteString(ln.Value)
			if dlt > 0 {
				bld.WriteString(fil)
			}
			bld.WriteString("\n")
		}
		return bld.String()
	}
	var _ = func(scr *workspaces.Workspace, ev events.Event, org string) string {
		var ch int
		var lns []string
		for value := range strings.SplitSeq(org, "\n") {
			ch++
			lns = append(lns, value)
		}
		const VerticalSpacer = "\n"
		var bld strings.Builder
		scr.Mutex.Lock()
		dlt := scr.Height - ch
		scr.Mutex.Unlock()
		var fil string
		if dlt > 0 {
			fil = strings.Repeat(VerticalSpacer, int(math.Floor(float64(dlt/2))))
			bld.WriteString(fil)
		}
		for _, ln := range lns {
			bld.WriteString(ln)
			bld.WriteString("\n")
		}
		if dlt > 0 {
			bld.WriteString(fil)
		}
		return bld.String()
	}
	var bld strings.Builder
	return &Stack{
		Render: func(scr *workspaces.Workspace, ev events.Event) string {
			bld.Reset()
			scr.Mutex.Lock()
			var c int
			var scs [][]*components.Component
			for _, com := range scr.Items {
				if com.Ignore != nil && com.Ignore() {
					continue
				}
				if com.Mode == components.ModePush || c == 0 {
					stk := make([]*components.Component, 1)
					stk[0] = com
					scs = append(scs, stk)
				} else if com.Mode == components.ModePop {
					scs[c-1] = append(scs[c-1], com)
				}
				c++
			}
			scr.Mutex.Unlock()
			for _, sec := range scs {
				if c := len(sec); c == 0 {
					continue
				} else {
					com := sec[c-1]
					if mnt, tkd := trk[com.Id]; !tkd || !mnt {
						trk[com.Id] = true
						if com.OnMount != nil {
							com.OnMount()
						}
					}
					bld.WriteString(jus(scr, ev, com))
				}
			}
			//return al(scr, ev, bld.String())
			return bld.String()
		},
	}
}
