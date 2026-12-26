package workspaces

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/web/lists"
	"github.com/razshare/frizzante/v2/tui/components"
)

type Workspace struct {
	lists.Async[*components.Component]
	Width  int
	Height int
}
