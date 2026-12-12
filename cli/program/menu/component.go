package menu

import (
	"embed"
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/generations"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/histories"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/libraries"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/sprint"
)

func Component(
	dispatcher chan events.Event,
	library *libraries.Library,
	history *histories.History,
	theme console.Theme,
	efs embed.FS,
) libraries.Component {
	const MainMenuCreateProjectId = 0
	const MainMenuDevId = 1
	const MainMenuConfigure = 2
	const MainMenuInstall = 3
	const MainMenuUpdate = 4
	const MainMenuMigrate = 5
	const MainMenuBuild = 6
	const MainMenuPrebuild = 7
	const MainMenuClearHistory = 8
	return libraries.Component{
		Render: func(event events.Event) string {
			return sprint.Menu(sprint.MenuOptions{
				Id:    "main",
				Event: event,
				Theme: theme,
				Items: []sprint.MenuItem{
					{Id: MainMenuCreateProjectId, Value: "create project"},
					{Id: MainMenuDevId, Value: "dev"},
					{Id: MainMenuConfigure, Value: "configure"},
					{Id: MainMenuInstall, Value: "install"},
					{Id: MainMenuUpdate, Value: "update"},
					{Id: MainMenuMigrate, Value: "migrate"},
					{Id: MainMenuBuild, Value: "build"},
					{Id: MainMenuPrebuild, Value: "prebuild"},
					{Id: MainMenuClearHistory, Value: "clear history"},
				},
				OnActivate: func(item sprint.MenuItem) {
					go events.Tick(dispatcher)
					switch item.Id {
					case MainMenuCreateProjectId:
						go func() {
							defer events.Tick(dispatcher)
							projectName := input.Prompt(dispatcher, library, theme, "give the project a name")
							if err := generations.Project(generations.ProjectOptions{
								Name: projectName,
								Efs:  efs,
							}); err != nil {
								histories.Error(history, theme, err)
								return
							}
							histories.Successf(history, theme, "project %s created with success!", projectName)
							step1 := fmt.Sprintf("1. cd %s", projectName)
							step2 := fmt.Sprintf("2. frizzante configure")
							step3 := fmt.Sprintf("3. frizzante migrate")
							step4 := fmt.Sprintf("4. frizzante dev")
							length1 := len(step1)
							length2 := len(step2)
							length3 := len(step3)
							length4 := len(step4)
							width := max(length1, length2)
							padding1 := strings.Repeat(" ", width-length1)
							padding2 := strings.Repeat(" ", width-length2)
							padding3 := strings.Repeat(" ", width-length3)
							padding4 := strings.Repeat(" ", width-length4)
							comment1 := fmt.Sprintf("%s#changes directory to %s", padding1, projectName)
							comment2 := fmt.Sprintf("%s#configures the project", padding2)
							comment3 := fmt.Sprintf("%s#migrates local database", padding3)
							comment4 := fmt.Sprintf("%s#starts development mode", padding4)
							histories.Tip(history, theme, strings.Join([]string{
								"## next steps",
								fmt.Sprintf("%s %s", step1, comment1),
								fmt.Sprintf("%s %s", step2, comment2),
								fmt.Sprintf("%s %s", step3, comment3),
								fmt.Sprintf("%s %s", step4, comment4),
							}, "\n"))
							return
						}()
						// Noop.
					case MainMenuDevId:
						// Noop.
					case MainMenuConfigure:
						// Noop.
					case MainMenuInstall:
						// Noop.
					case MainMenuUpdate:
						// Noop.
					case MainMenuMigrate:
						// Noop.
					case MainMenuBuild:
						// Noop.
					case MainMenuPrebuild:
						// Noop.
					case MainMenuClearHistory:
						// Noop.
					}
				},
				OnDeactivate: func() {
					go events.Tick(dispatcher)
				},
			})
		},
	}
}
