package libraries

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type Component struct {
	Mode   ComponentMode
	Render func(event events.Event) string
}
