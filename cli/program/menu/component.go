package menu

import (
	"embed"
	"fmt"

	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/actions"
	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/confirms"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/histories"
	"github.com/razshare/frizzante/v2/cli/tui/inputs"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Component(
	dispatcher chan events.Event,
	screen *screens.Screen,
	history *histories.History,
	theme console.Theme,
	efs embed.FS,
	flags program.Flags,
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
	configuring, setConfiguring := stores.Writable[bool]("menu", "configuring")
	return components.Component{
		Render: func(event events.Event) string {
			isHistoryFocused, setHistoryFocused := stores.Writable[bool]("history", "focused")
			defer func() { historyWasFocusedBefore = isHistoryFocused() }()
			var items []sprint.MenuItem
			if len(history.Items) > 1 {
				items = append(items, sprint.MenuItem{Id: MenuFocusHistory, Value: "focus history"})
			}
			var configure string
			if configuring() {
				configure = fmt.Sprintf("configure %s", animations.Frame("spinner"))
			} else {
				configure = "configure"
			}
			items = append(
				items,
				[]sprint.MenuItem{
					{Id: MenuCreateProjectId, Value: "create project"},
					{Id: MenuDevId, Value: "dev"},
					{Id: MenuConfigure, Value: configure},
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
				Disabled: isHistoryFocused(),
				Items:    items,
				OnActivate: func(item sprint.MenuItem) {
					go events.Tick(dispatcher)
					switch item.Id {
					case MenuCreateProjectId:
						go func() {
							defer events.Tick(dispatcher)
							if historyWasFocusedBefore && !isHistoryFocused() {
								return
							}
							var projectName string
							if projectName = input("give the project a name"); projectName == "" {
								failure("project name cannot be empty")
								return
							}
							if !actions.GenerateProject(failure, info, success, tip, confirm, efs, []string{}, projectName) {
								return
							}
						}()
						// Noop.
					case MenuDevId:
						// Noop.
					case MenuConfigure:
						if configuring() {
							return
						}
						go events.Tick(dispatcher)
						setConfiguring(true)
						go func() {
							actions.ConfigureProject(
								failure, info, success,
								*flags.Tags, *flags.Go, *flags.Bun, *flags.Air,
							)
							setConfiguring(false)
						}()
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
						if historyWasFocusedBefore && !isHistoryFocused() {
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
