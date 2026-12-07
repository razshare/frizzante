package inputs

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func String(options Options) string {
	if options.OnActivate == nil {
		options.OnActivate = func(value string) {
			// Noop.
		}
	}
	if options.OnDeactivate == nil {
		options.OnDeactivate = func() {
			// Noop.
		}
	}
	if options.OnTitleRender == nil {
		options.OnTitleRender = func(title string) string {
			return fmt.Sprintf(
				"%s🗒 %s%s\n",
				console.Color(options.Theme.Secondary), title, console.Bleach,
			)
		}
	}
	if options.OnValueRender == nil {
		options.OnValueRender = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				console.Color(options.Theme.Secondary),
				console.Color(options.Theme.Hint),
				console.Bleach,
				console.Color(options.Theme.UserInput), value,
			)
		}
	}
	value := stores.Get[string](options.Id, "value")
	var builder strings.Builder
	switch true {
	case events.Match(options.Event, keys.Enter):
		options.OnActivate(*value)
		options.Event.Ticker.Reset(1)
	case events.Match(options.Event, keys.Backspace):
		if length := len(*value); length > 0 {
			*value = (*value)[:length-1]
		}
	case events.Match(options.Event, keys.Escape):
		options.OnDeactivate()
		options.Event.Ticker.Reset(1)
	case events.Match(options.Event, keys.CtrlBackspace):
		if length := len(*value); length > 0 {
			var cutoff int
			for index := length - 1; index >= 0; index-- {
				if character := (*value)[index]; character == ' ' {
					cutoff = index
					break
				}

			}
			*value = (*value)[:cutoff]
		}
	default:
		content := string(options.Event.Data)
		*value = console.Printable(*value + content)
	}
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString(options.OnValueRender(*value))
	return builder.String()
}
