package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

func Input(options InputOptions) string {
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
				"%s┌⌯➤ %s%s\n",
				Color(options.Theme.Secondary), title, Bleach,
			)
		}
	}
	if options.OnValueRender == nil {
		options.OnValueRender = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
				Color(options.Theme.UserInput), value,
			)
		}
	}
	value, setValue := stores.Writable[string]("input", options.Id, "value")
	var builder strings.Builder
	switch true {
	case events.Is(options.Event, keys.Enter):
		options.OnActivate(value())
		setValue("")
	case events.Is(options.Event, keys.Backspace):
		if length := len(value()); length > 0 {
			setValue(value()[:length-1])
		}
	case events.Is(options.Event, keys.Escape):
		options.OnDeactivate()
		setValue("")
	case events.Is(options.Event, keys.CtrlBackspace):
		if length := len(value()); length > 0 {
			var cutoff int
			for index := length - 1; index >= 0; index-- {
				if character := value()[index]; character == ' ' {
					cutoff = index
					break
				}

			}
			setValue(value()[:cutoff])
		}
	default:
		content := string(options.Event.Data)
		newValue := value() + content
		setValue(Printable(newValue))
	}
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString(options.OnValueRender(value()))
	builder.WriteString(fmt.Sprintf(
		"%s⩩ %sbackspace delete • enter submit%s\n",
		Color(options.Theme.Secondary),
		Color(options.Theme.Hint), Bleach,
	))
	return Fill(options.Theme, strings.TrimSpace(builder.String()), ".")
}
