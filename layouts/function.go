package layouts

import (
	"github.com/razshare/frizzante/v2/events"
	"github.com/razshare/frizzante/v2/workspaces"
)

type Function func(screen *workspaces.Workspace, event events.Event) string
