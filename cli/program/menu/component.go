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
	var success console.Success = func(message string) {
		histories.Add(history, sprint.Success(theme, message))
		go events.Tick(dispatcher)
	}
	var failure console.Failure = func(message string) {
		histories.Add(history, sprint.Failure(theme, message))
		go events.Tick(dispatcher)
	}
	var tip console.Tip = func(message string) {
		histories.Add(history, sprint.Tip(theme, message))
		go events.Tick(dispatcher)
	}
	var info console.Info = func(message string) {
		histories.Add(history, sprint.Info(theme, message))
		go events.Tick(dispatcher)
	}
	var input console.Input = func(message string) string {
		return inputs.Prompt(dispatcher, screen, theme, message)
	}
	var confirm console.Confirm = func(message string) bool {
		return confirms.Prompt(dispatcher, screen, theme, message)
	}
	items, setItems := stores.Value[[]sprint.MenuItem]("menu/items")
	focus, setFocus := stores.Value[string]("app/focus")
	return components.Component{
		Id: "menu",
		OnMount: func() {
			setFocus("menu")
			setItems([]sprint.MenuItem{
				{Id: MenuCreateProjectId, RenderValue: func() string { return "create project" }},
				{Id: MenuDevId, RenderValue: func() string { return "dev" }},
				{Id: MenuConfigure, RenderValue: func() string {
					if focus() == "configure" {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("configuring... %s", spinner)
					}
					return "configure"
				}},
				{Id: MenuInstall, RenderValue: func() string {
					if focus() == "install" {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("installing... %s", spinner)
					}
					return "install"
				}},
				{Id: MenuUpdate, RenderValue: func() string { return "update" }},
				{Id: MenuMigrate, RenderValue: func() string { return "migrate" }},
				{Id: MenuBuild, RenderValue: func() string { return "build" }},
				{Id: MenuPrebuild, RenderValue: func() string { return "prebuild" }},
				{Id: MenuFocusHistory, RenderValue: func() string { return "focus history" }},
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
					switch item.Id {
					case MenuCreateProjectId:
						defer func() { go events.Tick(dispatcher) }()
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
						defer func() { go events.Tick(dispatcher) }()
						defer setFocus("menu")
						setFocus("configure")
						go events.Tick(dispatcher)
						actions.ConfigureProject(
							failure, info, success,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Air,
						)
					case MenuInstall:
						defer func() { go events.Tick(dispatcher) }()
						defer setFocus("menu")
						setFocus("install")
						go events.Tick(dispatcher)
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
						defer func() { go events.Tick(dispatcher) }()
						setFocus("history")
					}
				},
			})
		},
	}
}
