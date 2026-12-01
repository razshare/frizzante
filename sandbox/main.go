package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/menus"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/text"
)

//go:embed logo.txt
var logo string
var theme = colors.HexToRgba("#d24317")
var err = console.Run(os.Stdin, func(wait console.Wait) {
	var menu struct {
		CreateProject struct {
			active bool
		}
		Dev struct {
			active bool
		}
		Configure struct {
			active bool
		}
		Install struct {
			active bool
		}
		Update struct {
			active bool
		}
		Migrate struct {
			active bool
		}
		Build struct {
			active bool
		}
		PreBuild struct {
			active bool
		}
		PostBuild struct {
			active bool
		}
		Package struct {
			active bool
		}
		PackageWatch struct {
			active bool
		}
		Generate struct {
			active bool
		}
		AssemblyExplorer struct {
			active bool
		}
		Check struct {
			active bool
		}
		Format struct {
			active bool
		}
		Clean struct {
			active bool
		}
		Reset struct {
			active bool
		}
		LockPackages struct {
			active bool
		}
		Test struct {
			active bool
		}
		Version struct {
			active bool
		}
	}
	out := os.Stdout
	for event := wait(); !events.IsCtrlC(event); event = wait() {
		console.Render(event, out,
			text.WithForeground(theme, logo),
			menus.New(menus.Options{
				Id:        "menu",
				Event:     event,
				Color:     theme,
				Indicator: ">",
				Items: []string{
					"create project",
					"dev",
					"configure",
					"install",
					"update",
					"migrate",
					"build",
					"prebuild",
					"postbuild",
					"package",
					"package watch",
					"generate",
					"assembly explorer",
					"check",
					"format",
					"reset",
					"clear",
					"lock packages",
					"test",
					"version",
				},
				OnPick: func(_ int, value string) {
					if menu.CreateProject.active = value == "create project"; menu.CreateProject.active {
						console.Render(event, out, "created project selected!\r\n")
					}
				},
			}),
		)
	}
})

func main() {
	if err != nil {
		log.Fatal(err)
	}
}
