package screens

import (
	"slices"

	"github.com/razshare/frizzante/v2/cli/tui/components"
)

func Append(scr *Screen, it *components.Component) (rm func()) {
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
