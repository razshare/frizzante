package layouts

import (
	"github.com/razshare/frizzante/v2/tui/events"
	"github.com/razshare/frizzante/v2/tui/workspaces"
)

type Function func(screen *workspaces.Workspace, event events.Event) string
