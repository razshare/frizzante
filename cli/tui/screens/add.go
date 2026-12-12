package screens

import (
	"slices"

	"github.com/razshare/frizzante/v2/cli/tui/components"
)

func Add(library *Screen, item components.Component) (remove func()) {
	library.Mutex.Lock()
	defer library.Mutex.Unlock()
	library.Items = append(library.Items, &item)
	remove = func() {
		library.Mutex.Lock()
		defer library.Mutex.Unlock()
		for index, componentLocal := range library.Items {
			if componentLocal == &item {
				library.Items = slices.Delete(library.Items, index, index+1)
				return
			}
		}
	}
	return
}
