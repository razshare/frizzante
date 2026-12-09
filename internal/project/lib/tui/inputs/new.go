package inputs

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/stores"
)

func New(options Options) string {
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
				"%s┏🗒 %s%s\n",
				console.ColorText(options.Theme.Secondary), title, console.Bleach,
			)
		}
	}
	if options.OnValueRender == nil {
		options.OnValueRender = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				console.ColorText(options.Theme.Secondary),
				console.ColorText(options.Theme.Hint),
				console.Bleach,
				console.ColorText(options.Theme.UserInput), value,
			)
		}
	}
	value := stores.Get[string]("input", options.Id, "value")
	var builder strings.Builder
	switch true {
	case events.Match(options.Event, keys.Enter):
		options.OnActivate(*value)
		defer func() { *value = "" }()
	case events.Match(options.Event, keys.Backspace):
		if length := len(*value); length > 0 {
			*value = (*value)[:length-1]
		}
	case events.Match(options.Event, keys.Escape):
		options.OnDeactivate()
		defer func() { *value = "" }()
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
	builder.WriteString(fmt.Sprintf(
		"%s• %sbackspace delete • enter submit%s\n",
		console.ColorText(options.Theme.Secondary),
		console.ColorText(options.Theme.Hint), console.Bleach,
	))
	return builder.String()
}
