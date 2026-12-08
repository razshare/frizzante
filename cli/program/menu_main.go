package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/menus"
)

func MenuMain(options MenuOptions) string {
	event := options.Event
	theme := options.Theme
	const MainMenuCreateProjectId = 0
	const MainMenuDevId = 1
	const MainMenuConfigure = 2
	const MainMenuInstall = 3
	const MainMenuUpdate = 4
	const MainMenuMigrate = 5
	const MainMenuBuild = 6
	const MainMenuPrebuild = 7
	const MainMenuClearHistory = 8
	return menus.New(menus.Options{
		Id:     "main",
		Event:  event,
		Theme:  theme,
		Ticker: options.Ticker,
		Items: []menus.Item{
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
		OnActivate: func(item menus.Item) {
			switch item.Id {
			case MainMenuCreateProjectId:
				State.CreateProject.Active = true
			case MainMenuDevId:
				State.Dev.Active = true
			case MainMenuConfigure:
				State.Configure.Active = true
			case MainMenuInstall:
				State.Install.Active = true
			case MainMenuUpdate:
				State.Update.Active = true
			case MainMenuMigrate:
				State.Migrate.Active = true
			case MainMenuBuild:
				State.Build.Active = true
			case MainMenuPrebuild:
				State.PreBuild.Active = true
			case MainMenuClearHistory:
				clear(State.History)
				options.Ticker.Reset(1)
			}
		},
		OnDeactivate: func() {
			// Noop.
		},
	})
}
