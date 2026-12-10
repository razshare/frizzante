package console

import (
	"fmt"
	"strings"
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
				"%s┏🗒 %s%s\n",
				ColorText(options.Theme.Secondary), title, Bleach,
			)
		}
	}
	if options.OnValueRender == nil {
		options.OnValueRender = func(value string) string {
			return fmt.Sprintf(
				"%s│ %s⁋/>%s %s%s\n",
				ColorText(options.Theme.Secondary),
				ColorText(options.Theme.Hint),
				Bleach,
				ColorText(options.Theme.UserInput), value,
			)
		}
	}
	value := StoreGet[string]("input", options.Id, "value")
	var builder strings.Builder
	switch true {
	case AppEventIs(options.Event, Enter):
		options.OnActivate(*value)
		defer func() { *value = "" }()
	case AppEventIs(options.Event, Backspace):
		if length := len(*value); length > 0 {
			*value = (*value)[:length-1]
		}
	case AppEventIs(options.Event, Escape):
		options.OnDeactivate()
		defer func() { *value = "" }()
	case AppEventIs(options.Event, CtrlBackspace):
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
		*value = Printable(*value + content)
	}
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString(options.OnValueRender(*value))
	builder.WriteString(fmt.Sprintf(
		"%s• %sbackspace delete • enter submit%s\n",
		ColorText(options.Theme.Secondary),
		ColorText(options.Theme.Hint), Bleach,
	))
	return builder.String()
}
