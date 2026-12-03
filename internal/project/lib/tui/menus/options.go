package menus

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type Options struct {
	Id       string
	Event    events.Event
	Items    []string
	OnChange func(index int, value string) string
	OnPick   func(index int, value string)
	Height   int
}
