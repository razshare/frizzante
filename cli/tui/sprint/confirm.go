package sprint

import (
	"fmt"
	"strings"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/keys"
)

func Confirm(options ConfirmOptions) string {
	if options.OnActivate == nil {
		options.OnActivate = func(confirmed bool) {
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
				"%s╭⌯➤ %s%s",
				Color(options.Theme.Secondary), title, Bleach,
			)
		}
	}
	if options.OnValueRender == nil {
		options.OnValueRender = func(value bool) string {
			if value {
				return fmt.Sprintf(
					"%s ⛨ confirmation required %sY%s/%sn%s\n",
					Color(options.Theme.Hint),
					Color(options.Theme.Secondary),
					Color(options.Theme.Hint),
					Color(options.Theme.UserInput),
					Bleach,
				)
			}
			return fmt.Sprintf(
				"%s ⛨ confirmation required %sy%s/%sN%s\n",
				Color(options.Theme.Hint),
				Color(options.Theme.UserInput),
				Color(options.Theme.Hint),
				Color(options.Theme.Secondary),
				Bleach,
			)
		}
	}
	value, setValue := console.Store[bool]("confirm", options.Id, "value")
	defer func() { setValue(value) }()
	var builder strings.Builder
	switch true {
	case events.Is(options.Event, keys.Enter):
		options.OnActivate(value)
		value = false
	case events.Is(options.Event, 'y'):
		options.OnActivate(true)
		value = false
	case events.Is(options.Event, 'n'):
		options.OnActivate(false)
		value = false
	case events.Is(options.Event, keys.ArrowLeft...) ||
		events.Is(options.Event, keys.CtrlArrowLeft...):
		if options.AllowOverflow {
			value = !value
		} else {
			value = true
		}
	case events.Is(options.Event, keys.ArrowRight...) ||
		events.Is(options.Event, keys.CtrlArrowRight...):
		if options.AllowOverflow {
			value = !value
		} else {
			value = false
		}
	}
	builder.WriteString(options.OnTitleRender(options.Id))
	builder.WriteString(options.OnValueRender(value))
	builder.WriteString(fmt.Sprintf(
		"%s⩩ %sarrows siwtch • enter submit%s\n",
		Color(options.Theme.Secondary),
		Color(options.Theme.Hint), Bleach,
	))
	return Fill(options.Theme, strings.TrimSpace(builder.String()), "")
}
