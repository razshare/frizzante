package layouts

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/workspaces"
)

type Function func(screen *workspaces.Workspace, event events.Event) string
