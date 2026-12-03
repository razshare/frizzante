package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/menus"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/text"
)

//go:embed logo.txt
var logo string
var in = os.Stdin
var out = os.Stdout
var theme = colors.HexToRgba("#d24317")
var err = console.Run(console.RunOptions{
	In:    in,
	Out:   out,
	Delay: 2 * time.Second,
	Handler: func(next console.Next) {
		for event, render := next(); !events.IsCtrlC(event); event, render = next() {
			builder := event.Builder
			builder.WriteString(text.WithForeground(theme, console.Logo(logo)))
			builder.WriteString(menus.New(menus.Options{
				Id:     "menu",
				Event:  event,
				Height: 5,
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
				OnChange: func(_ int, value string) string {
					return text.WithForeground(theme, fmt.Sprintf("> %s", value))
				},
				OnPick: func(_ int, value string) {
					//if menu.CreateProject.active = value == "create project"; menu.CreateProject.active {
					//	defer builder.WriteString("created project selected!")
					//}
				},
			}))
			render(event)
		}
	},
})

func main() {
	if err != nil {
		log.Fatal(err)
	}
}
