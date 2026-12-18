package menu

import (
	"embed"

	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/actions"
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/confirms"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/histories"
	"github.com/razshare/frizzante/v2/cli/tui/inputs"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/storage"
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
	var success console.Success = func(message string) {
		defer func() { go events.Tick(dispatcher) }()
		histories.Add(history, sprint.Success(theme, message))
	}
	var failure console.Failure = func(message string) {
		defer func() { go events.Tick(dispatcher) }()
		histories.Add(history, sprint.Failure(theme, message))
	}
	var tip console.Tip = func(message string) {
		defer func() { go events.Tick(dispatcher) }()
		histories.Add(history, sprint.Tip(theme, message))
	}
	var info console.Info = func(message string) {
		defer func() { go events.Tick(dispatcher) }()
		histories.Add(history, sprint.Info(theme, message))
	}
	var input console.Input = func(message string) string {
		defer func() { go events.Tick(dispatcher) }()
		return inputs.Prompt(screen, theme, message)
	}
	var confirm console.Confirm = func(message string) bool {
		defer func() { go events.Tick(dispatcher) }()
		return confirms.Prompt(screen, theme, message)
	}
	items, setItems := storage.Value[[]sprint.MenuItem]("menu/items")
	focus, setFocus := storage.Value[string]("app/focus")
	return components.Component{
		Id: "menu",
		OnMount: func() {
			setFocus("menu")
			setItems([]sprint.MenuItem{
				{Id: MenuCreateProjectId, Value: "create project"},
				{Id: MenuDevId, Value: "dev"},
				{Id: MenuConfigure, Value: "configure"},
				{Id: MenuInstall, Value: "install"},
				{Id: MenuUpdate, Value: "update"},
				{Id: MenuMigrate, Value: "migrate"},
				{Id: MenuBuild, Value: "build"},
				{Id: MenuPrebuild, Value: "prebuild"},
				{Id: MenuFocusHistory, Value: "focus history"},
			})
		},
		Render: func(event events.Event) string {
			disabled := focus() != "menu"
			return sprint.Menu(sprint.MenuOptions{
				Title:    "menu",
				Event:    event,
				Theme:    theme,
				Disabled: disabled,
				Items:    items(),
				OnActivate: func(item sprint.MenuItem) {
					go events.Tick(dispatcher)
					switch item.Id {
					case MenuCreateProjectId:
						var projectName string
						if projectName = input("give the project a name"); projectName == "" {
							failure("project name cannot be empty")
							return
						}
						if !actions.GenerateProject(failure, info, success, tip, confirm, efs, []string{}, projectName) {
							return
						}
						// Noop.
					case MenuDevId:
						// Noop.
					case MenuConfigure:
						actions.ConfigureProject(
							failure, info, success,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Air,
						)
					case MenuInstall:
						actions.Install(
							failure, info, success,
							*flags.Go, *flags.Bun,
						)
					case MenuUpdate:
						// Noop.
					case MenuMigrate:
						// Noop.
					case MenuBuild:
						// Noop.
					case MenuPrebuild:
						// Noop.
					case MenuFocusHistory:
						setFocus("history")
					}
				},
			})
		},
	}
}
