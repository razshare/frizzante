package console

import (
	"fmt"
	"log"
)

type RenderOptions struct {
	Event   Event
	Counter *int
}

func Render(options RenderOptions) {
	event := options.Event
	var followsCarriage bool
	var content = event.App.Builder.String()
	event.App.Builder.Reset()
	defer func() {
		*options.Counter++
		event.App.Height = 0
		event.App.Builder.Reset()
	}()
	for _, character := range content {
		if character == '\n' && !followsCarriage {
			event.App.Builder.WriteRune('\r')
		}
		if character == '\n' {
			event.App.Height++
		}
		event.App.Builder.WriteRune(character)
		followsCarriage = character == '\r'
	}
	if *options.Counter > 0 && event.App.Height > 0 {
		_, _ = event.App.Out.WriteString(fmt.Sprintf("\033[%dA", event.App.Height))
		_, _ = event.App.Out.WriteString("\033[0J")
	}
	content = event.App.Builder.String()
	if _, err := event.App.Out.WriteString(content); err != nil {
		log.Fatal(err)
	}
}
