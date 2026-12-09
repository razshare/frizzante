package program

import (
	"fmt"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/inputs"
)

func MenuCreateProject(options MenuOptions) string {
	event := options.Event
	theme := options.Theme
	const key = "menu_create_project"
	return inputs.New(inputs.Options{
		Id:    "give the project a name",
		Event: event,
		Theme: theme,
		OnActivate: func(value string) {
			defer Tick()
			SpinStart(key, "creating project...")
			go func() {
				defer Tick()
				time.Sleep(3 * time.Second)
				SpinStop(key)
				State.CreateProject.Active = false
				State.CreateProject.ProjectName = value
				Log(console.Success(theme, fmt.Sprintf("project %s created", value)))
			}()
		},
		OnDeactivate: func() {
			defer Tick()
			SpinStop(key)
			State.CreateProject.Active = false
			State.CreateProject.ProjectName = ""
			Log("project creation canceled")
		},
	})
}
