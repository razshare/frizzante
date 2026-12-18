package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/storage"
)

func Input(options InputOptions) string {
	if options.OnActivate == nil {
		options.OnActivate = func(value string) {
			// Noop.
		}
	}
	if options.RenderTitle == nil {
		options.RenderTitle = func(title string) string {
			return fmt.Sprintf(
				"%s┌⌯➤ %s%s\n",
				Color(options.Theme.Secondary), title, Bleach,
			)
		}
	}
	if options.RenderValue == nil {
		options.RenderValue = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				Color(options.Theme.Secondary),
				Color(options.Theme.Hint),
				Bleach,
				Color(options.Theme.UserInput), value,
			)
		}
	}
	value, setValue := storage.Value[string](fmt.Sprintf("input/%s/value", options.Id))
	var builder strings.Builder
	switch true {
	case events.Is(options.Event, keys.Enter):
		capture := value()
		go options.OnActivate(capture)
		setValue("")
	case events.Is(options.Event, keys.Backspace):
		if length := len(value()); length > 0 {
			setValue(value()[:length-1])
		}
	case events.Is(options.Event, keys.Escape):
		go options.OnActivate("")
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
	builder.WriteString(options.RenderTitle(options.Id))
	builder.WriteString(options.RenderValue(value()))
	builder.WriteString(fmt.Sprintf(
		"%s⩩ %sbackspace delete • enter submit%s\n",
		Color(options.Theme.Secondary),
		Color(options.Theme.Hint), Bleach,
	))
	return Fill(options.Theme, strings.TrimSpace(builder.String()), ".")
}
