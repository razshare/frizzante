package workspaces

import (
	"slices"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
)

func Append(scr *Workspace, it *components.Component) (rm func()) {
	scr.Mutex.Lock()
	defer scr.Mutex.Unlock()
	scr.Items = append(scr.Items, it)
	rm = func() {
		scr.Mutex.Lock()
		defer scr.Mutex.Unlock()
		for i, com := range scr.Items {
			if com == it {
				scr.Items = slices.Delete(scr.Items, i, i+1)
				return
			}
		}
	}
	return
}
