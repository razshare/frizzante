package console

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

func Render(event events.Event, out *os.File, items ...string) {
	var followsCarriage bool
	var content = strings.Join(items, "")
	defer func() {
		Height = 0
		Builder.Reset()
	}()
	for _, character := range content {
		if character == '\n' && !followsCarriage {
			Builder.WriteRune('\r')
		}
		if character == '\n' {
			Height++
		}
		Builder.WriteRune(character)
		followsCarriage = character == '\r'
	}
	if event.Type != events.EventTypeStart && Height > 0 {
		_, _ = fmt.Fprintf(out, "\033[%dA", Height)
		_, _ = out.WriteString("\033[0J")
	}
	content = Builder.String()
	if _, err := out.WriteString(content); err != nil {
		log.Fatal(err)
	}
}
