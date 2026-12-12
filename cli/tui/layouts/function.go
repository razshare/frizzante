package layouts

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
)

type Function func(screen *screens.Screen, event events.Event) string
