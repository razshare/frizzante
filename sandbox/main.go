package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/menus"
)

//go:embed logo.txt
var logo string
var in = os.Stdin
var out = os.Stdout
var theme = colors.HexToRgba("#FF5F00")
var light = colors.HexToRgba("#FF8700")
var err = console.Run(console.RunOptions{
	In:      in,
	Out:     out,
	Handler: handler,
})

func handler(next console.Next) {
	for event := next(); !events.IsCtrlC(event); event = next() {
		//app := event.Builder
		//app.WriteString(console.Color(theme))
		//app.WriteString(console.Box(logo))
		//app.WriteString(console.Bleach)
		//event.Render()

		//=================================================

		app := event.Builder
		app.WriteString(console.Color(theme))
		app.WriteString(console.Box(logo))
		app.WriteString(console.Bleach)
		switch true {
		case State.CreateProject.Active:
			app.WriteString("project \ncreated!\n")
		default:
			app.WriteString(menus.New(menus.Options{
				Id:    "menu",
				Event: event,
				Theme: theme,
				Light: light,
				Items: []menus.Item{
					{Id: 0, Value: "create project", OnActive: func() {
						State.CreateProject.Active = true
					}},
					{Id: 1, Value: "dev", OnActive: func() {
						State.Dev.Active = true
					}},
					{Id: 2, Value: "configure", OnActive: func() {
						State.Configure.Active = true
					}},
					{Id: 3, Value: "install", OnActive: func() {
						State.Install.Active = true
					}},
					{Id: 4, Value: "update", OnActive: func() {
						State.Update.Active = true
					}},
					{Id: 5, Value: "migrate", OnActive: func() {
						State.Migrate.Active = true
					}},
					{Id: 6, Value: "build", OnActive: func() {
						State.Build.Active = true
					}},
					{Id: 7, Value: "prebuild", OnActive: func() {
						State.PreBuild.Active = true
					}},
				},
			}))
		}
		app.WriteString(console.Color(light))
		app.WriteString("•")
		app.WriteString(console.Bleach)
		event.Render()
		//event.Ticker.Reset(100 * time.Millisecond)
	}
	_, _ = out.WriteString("\r\n")
}

func main() {
	if err != nil {
		log.Fatal(err)
	}
}
