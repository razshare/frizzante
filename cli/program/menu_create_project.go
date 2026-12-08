package program

import (
	"fmt"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/hestory"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/inputs"
)

func MenuCreateProject(options MenuOptions) string {
	event := options.Event
	theme := options.Theme
	return inputs.New(inputs.Options{
		Id:     "give the project a name",
		Event:  event,
		Theme:  theme,
		Ticker: options.Ticker,
		OnActivate: func(value string) {
			State.CreateProject.Active = false
			State.CreateProject.ProjectName = value
			State.History = append(State.History, hestory.Item{
				CreatedAt: time.Now(),
				Value: fmt.Sprintf(
					"%sproject %s%s%s%s%s created",
					console.Color(theme.Info),
					console.Bold,
					console.Color(theme.Primary),
					value,
					console.Bleach,
					console.Color(theme.Info),
				),
			})
		},
		OnDeactivate: func() {
			State.CreateProject.Active = false
			State.CreateProject.ProjectName = ""
			State.History = append(State.History, hestory.Item{
				CreatedAt: time.Now(),
				Value:     "project creation canceled",
			})
		},
	})
}
