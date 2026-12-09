package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/inputs"
)

func MenuInput(options MenuOptions) string {
	event := options.Event
	theme := options.Theme
	id := State.MenuInput.Id
	return inputs.New(inputs.Options{
		Id:    id,
		Event: event,
		Theme: theme,
		OnActivate: func(value string) {
			go func() {
				defer Tick()
				State.MenuInput.Quit = false
				State.MenuInput.Active = false
				State.MenuInput.Value <- value
			}()
		},
		OnDeactivate: func() {
			go func() {
				defer Tick()
				State.MenuInput.Quit = true
				State.MenuInput.Active = false
				State.MenuInput.Value <- ""
			}()
		},
	})
}
