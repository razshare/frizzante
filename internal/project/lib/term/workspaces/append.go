package workspaces

import (
	"slices"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
)

func Append(ws *Workspace, com *components.Component) (rm func()) {
	ws.Mutex.Lock()
	defer ws.Mutex.Unlock()
	ws.Items = append(ws.Items, com)
	rm = func() {
		ws.Mutex.Lock()
		defer ws.Mutex.Unlock()
		for i, it := range ws.Items {
			if it == it {
				ws.Items = slices.Delete(ws.Items, i, i+1)
				return
			}
		}
	}
	return
}
