package workspaces

import (
	"github.com/razshare/frizzante/v2/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/web/lists"
)

type Workspace struct {
	lists.Async[*components.Component]
	Width  int
	Height int
}
