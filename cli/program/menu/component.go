package menu

import (
	"context"
	"embed"
	"fmt"
	"strings"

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
	const MenuDev = 1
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
		go events.Tick(dispatcher)
		return inputs.Prompt(dispatcher, screen, theme, message, func() { go events.Tick(dispatcher) })
	}
	var confirm console.Confirm = func(message string) bool {
		go events.Tick(dispatcher)
		return confirms.Prompt(dispatcher, screen, theme, message, func() { go events.Tick(dispatcher) })
	}
	ctx, setContext := stores.Value[context.Context]("menu/context")
	cancel, setCancel := stores.Value[context.CancelFunc]("menu/cancel")
	focus, setFocus := stores.Value[string]("app/focus")
	message, setMessage := stores.Value[string]("app/message")
	items, setItems := stores.Value[[]sprint.MenuItem]("menu/items")
	filteredItems, setFilteredItems := stores.Value[[]sprint.MenuItem]("menu/filtered_items")
	dev, setDev := stores.Value[bool]("menu/dev")
	create, setCreate := stores.Value[bool]("menu/create")
	configure, setConfigure := stores.Value[bool]("menu/configure")
	install, setInstall := stores.Value[bool]("menu/install")
	update, _ := stores.Value[bool]("menu/update")
	migrate, setMigrate := stores.Value[bool]("menu/migrate")
	build, setBuild := stores.Value[bool]("menu/build")
	prebuild, setPrebuild := stores.Value[bool]("menu/prebuild")
	return components.Component{
		Id: "menu",
		OnMount: func() {
			setFocus("menu")
			contextLocal, cancelLocal := context.WithCancel(context.Background())
			setContext(contextLocal)
			setCancel(cancelLocal)
			setItems([]sprint.MenuItem{
				{Id: MenuCreateProjectId, RenderValue: func() string {
					if create() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("creating project...%s", spinner)
					}
					return "create project"
				}},
				{Id: MenuDev, RenderValue: func() string {
					if dev() {
						spinner := animations.Frame("spinner/slow", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("dev server started...%s", spinner)
					}
					return "start dev server"
				}},
				{Id: MenuConfigure, RenderValue: func() string {
					if configure() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("configuring project...%s", spinner)
					}
					return "configure"
				}},
				{Id: MenuInstall, RenderValue: func() string {
					if install() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("installing packages...%s", spinner)
					}
					return "install"
				}},
				{Id: MenuUpdate, RenderValue: func() string {
					if update() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("updating packages...%s", spinner)
					}
					return "update"
				}},
				{Id: MenuMigrate, RenderValue: func() string {
					if migrate() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("migrating database...%s", spinner)
					}
					return "migrate"
				}},
				{Id: MenuBuild, RenderValue: func() string {
					if build() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("building project...%s", spinner)
					}
					return "build"
				}},
				{Id: MenuPrebuild, RenderValue: func() string {
					if prebuild() {
						spinner := animations.Frame("spinner", func() { events.Tick(dispatcher) })
						return fmt.Sprintf("running prebuild checkpoint...%s", spinner)
					}
					return "prebuild"
				}},
				{Id: MenuFocusHistory, RenderValue: func() string { return "focus history" }},
			})
			setFilteredItems(items())
		},
		Render: func(event events.Event) string {
			return sprint.Menu(sprint.MenuOptions{
				Title:    "menu",
				Event:    event,
				Theme:    theme,
				Disabled: focus() != "menu",
				Items:    filteredItems(),
				OnSearch: func(search string) {
					var filtered []sprint.MenuItem
					for _, item := range items() {
						if strings.Contains(item.RenderValue(), search) {
							filtered = append(filtered, item)
						}
					}
					setFilteredItems(filtered)
					go events.Tick(dispatcher)
				},
				OnActivate: func(item sprint.MenuItem) {
					if message() == "skip_activate" {
						setMessage("")
						return
					}
					switch item.Id {
					case MenuCreateProjectId:
						defer func() { go events.Tick(dispatcher) }()
						defer setCreate(false)
						setCreate(true)
						go events.Tick(dispatcher)
						var projectName string
						if projectName = input("give the project a name"); projectName == "" {
							failure("project name cannot be empty")
							return
						}
						if !actions.GenerateProject(failure, info, success, tip, confirm, efs, []string{}, projectName) {
							return
						}
					case MenuDev:
						if dev() {
							cancel()()
							setDev(false)
							return
						}
						defer func() { go events.Tick(dispatcher) }()
						go events.Tick(dispatcher)
						setDev(true)
						actions.Dev(
							ctx(),
							failure, info,
							*flags.Air, *flags.Bun, efs,
						)
						info("dev server stopped")
					case MenuConfigure:
						defer func() { go events.Tick(dispatcher) }()
						defer setConfigure(false)
						setConfigure(true)
						go events.Tick(dispatcher)
						actions.ConfigureProject(
							context.Background(),
							failure, info, success,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Air,
						)
					case MenuInstall:
						defer func() { go events.Tick(dispatcher) }()
						defer setInstall(false)
						setInstall(true)
						go events.Tick(dispatcher)
						actions.Install(
							context.Background(),
							failure, info, success,
							*flags.Go, *flags.Bun,
						)
					case MenuUpdate:
						// Noop.
					case MenuMigrate:
						defer func() { go events.Tick(dispatcher) }()
						defer setMigrate(false)
						setMigrate(true)
						go events.Tick(dispatcher)
						actions.Migrate(
							context.Background(),
							failure, info, success,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Output,
						)
					case MenuBuild:
						defer func() { go events.Tick(dispatcher) }()
						defer setBuild(false)
						setBuild(true)
						go events.Tick(dispatcher)
						actions.Build(
							context.Background(),
							failure, info, success,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Output,
						)
					case MenuPrebuild:
						defer func() { go events.Tick(dispatcher) }()
						defer setPrebuild(false)
						setPrebuild(true)
						go events.Tick(dispatcher)
						actions.Prebuild(
							context.Background(),
							failure, info,
							*flags.Tags, *flags.Go, *flags.Bun, *flags.Output,
						)
					case MenuFocusHistory:
						defer func() { go events.Tick(dispatcher) }()
						setFocus("history")
					}
				},
			})
		},
	}
}
