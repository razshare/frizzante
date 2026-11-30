package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
)

//go:embed logo.txt
var Logo string
var Primary = colors.HexToRgba("#d24317")

var err = console.RunApp(os.Stdin, os.Stdout, func(next func() console.Event) {
	var active = new(int)
	var counter = new(int)
	for event := next(); !console.IsCtrlC(event); event = next() {
		if console.IsKey(console.IsKeyOptions{Event: event, Key: console.KeyEnter}) {
			continue
		}
		console.Write(console.WriteOptions{
			Event: event,
			Color: Primary,
			Text:  Logo,
		})
		console.Menu(console.MenuOptions{
			Event:     event,
			Active:    active,
			Color:     Primary,
			Indicator: ">",
			Items: []string{
				"first item",
				"second item",
			},
		})
		console.Render(console.RenderOptions{
			Event:   event,
			Counter: counter,
		})
	}
})

func main() {
	if err != nil {
		log.Fatal(err)
	}
}
