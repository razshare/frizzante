package layouts

import (
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/workspaces"
)

type Function func(screen *workspaces.Workspace, event events.Event) string
