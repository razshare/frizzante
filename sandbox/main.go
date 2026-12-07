package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/hestory"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
	"github.com/razshare/frizzante/v2/sandbox/program"
)

//go:embed logo.txt
var logo string
var in = os.Stdin
var out = os.Stdout
var theme = themes.Theme{
	Primary:   colors.HexToRgba("#FF5F00"),
	Secondary: colors.HexToRgba("#FF8700"),
	UserInput: colors.HexToRgba("#ccd1c7"),
	Hint:      colors.HexToRgba("#605b5b"),
	Tip:       colors.HexToRgba("#990033"),
	Info:      colors.HexToRgba("#0099ff"),
	Success:   colors.HexToRgba("#009933"),
	Warning:   colors.HexToRgba("#ff9900"),
	Danger:    colors.HexToRgba("#ff3300"),
}
var header strings.Builder
var builder strings.Builder

func handler(next console.Next) {
	defer func() { _, _ = out.WriteString("\r\n") }()
	for event, render := next(); !events.Match(event, keys.CtrlC); event, render = next() {
		paint(event, render)
	}
}

func paint(event events.Event, render console.Render) {
	builder.Reset()
	writeLogo(event)
	writeTrace(event)
	writeBody(event)
	writeFooter(event)
	render(&event, builder.String())
}

func writeLogo(_ events.Event) {
	builder.WriteString(console.Color(theme.Primary))
	builder.WriteString(console.Box(logo))
	builder.WriteString(console.Bleach)
	builder.WriteString("\n")
}

func trace(value string) {
	program.State.History = append(program.State.History, hestory.Item{
		CreatedAt: time.Now(),
		Value:     value,
	})
}

func writeTrace(_ events.Event) {
	if length := len(program.State.History); length > 0 {
		builder.WriteString(hestory.New(hestory.Options{
			Id:    "trace",
			Theme: theme,
			Items: program.State.History,
		}))
	}
}

func writeBody(event events.Event) {
	switch true {
	case program.State.CreateProject.Active:
		builder.WriteString(program.CreateProject(event, theme))
		builder.WriteString(fmt.Sprintf(
			"%s│ %sbackspace delete • enter submit%s\n",
			console.Color(theme.Secondary),
			console.Color(theme.Hint), console.Bleach,
		))
	default:
		builder.WriteString(program.MainMenu(event, theme))
		builder.WriteString(fmt.Sprintf(
			"%s│ %s↑ up • ↓ down • enter submit • esc back%s\n",
			console.Color(theme.Secondary),
			console.Color(theme.Hint), console.Bleach,
		))
	}
}

func writeFooter(_ events.Event) {
	builder.WriteString(console.Color(theme.Secondary))
	builder.WriteString("•")
	builder.WriteString(console.Bleach)
	//builder.WriteString(events.Dump(event))
}

func main() {
	if err := console.Run(console.RunOptions{
		In:      in,
		Out:     out,
		Handler: handler,
	}); err != nil {
		log.Fatal(err)
	}
}
