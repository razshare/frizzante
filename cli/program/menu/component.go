package menu

import (
	"embed"
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/generations"
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/confirms"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/histories"
	"github.com/razshare/frizzante/v2/cli/tui/inputs"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Component(
	dispatcher chan events.Event,
	screen *screens.Screen,
	history *histories.History,
	theme console.Theme,
	efs embed.FS,
) components.Component {
	const MenuCreateProjectId = 0
	const MenuDevId = 1
	const MenuConfigure = 2
	const MenuInstall = 3
	const MenuUpdate = 4
	const MenuMigrate = 5
	const MenuBuild = 6
	const MenuPrebuild = 7
	const MenuFocusHistory = 8
	var historyWasFocusedBefore bool
	var success console.Success = func(message string) {
		histories.Add(history, sprint.Success(theme, message))
	}
	var failure console.Failure = func(message string) {
		histories.Add(history, sprint.Failure(theme, message))
	}
	var tip console.Tip = func(message string) {
		histories.Add(history, sprint.Tip(theme, message))
	}
	var info console.Info = func(message string) {
		histories.Add(history, sprint.Info(theme, message))
	}
	var input console.Input = func(message string) string {
		return inputs.Prompt(dispatcher, screen, theme, message)
	}
	var confirm console.Confirm = func(message string) bool {
		return confirms.Prompt(dispatcher, screen, theme, message)
	}
	return components.Component{
		Render: func(event events.Event) string {
			isHistoryFocused, setHistoryFocused := console.Store[bool]("history", "focused")
			defer func() { historyWasFocusedBefore = isHistoryFocused }()
			var items []sprint.MenuItem
			if len(history.Items) > 1 {
				items = append(items, sprint.MenuItem{Id: MenuFocusHistory, Value: "focus history"})
			}
			items = append(
				items,
				[]sprint.MenuItem{
					{Id: MenuCreateProjectId, Value: "create project"},
					{Id: MenuDevId, Value: "dev"},
					{Id: MenuConfigure, Value: "configure"},
					{Id: MenuInstall, Value: "install"},
					{Id: MenuUpdate, Value: "update"},
					{Id: MenuMigrate, Value: "migrate"},
					{Id: MenuBuild, Value: "build"},
					{Id: MenuPrebuild, Value: "prebuild"},
				}...,
			)
			return sprint.Menu(sprint.MenuOptions{
				Id:       "main",
				Event:    event,
				Theme:    theme,
				Disabled: isHistoryFocused,
				Items:    items,
				OnActivate: func(item sprint.MenuItem) {
					go events.Tick(dispatcher)
					switch item.Id {
					case MenuCreateProjectId:
						go func() {
							defer events.Tick(dispatcher)
							if historyWasFocusedBefore && !isHistoryFocused {
								return
							}
							var projectName string
							if projectName = input("give the project a name"); projectName == "" {
								failure("project name cannot be empty")
								return
							}
							if err := generations.Project(generations.ProjectOptions{
								Name:    projectName,
								Efs:     efs,
								Confirm: confirm,
								Info:    info,
								Success: success,
							}); err != nil {
								failure(err.Error())
								return
							}
							success(fmt.Sprintf("project %s created with success!", projectName))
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
							tip(strings.Join([]string{
								"## next steps",
								fmt.Sprintf("%s %s", step1, comment1),
								fmt.Sprintf("%s %s", step2, comment2),
								fmt.Sprintf("%s %s", step3, comment3),
								fmt.Sprintf("%s %s", step4, comment4),
							}, "\n"))
							return
						}()
						// Noop.
					case MenuDevId:
						// Noop.
					case MenuConfigure:
						// Noop.
					case MenuInstall:
						// Noop.
					case MenuUpdate:
						// Noop.
					case MenuMigrate:
						// Noop.
					case MenuBuild:
						// Noop.
					case MenuPrebuild:
						// Noop.
					case MenuFocusHistory:
						defer func() { go events.Tick(dispatcher) }()
						if historyWasFocusedBefore && !isHistoryFocused {
							return
						}
						setHistoryFocused(true)
					}
				},
				OnDeactivate: func() {
					go events.Tick(dispatcher)
				},
			})
		},
	}
}
