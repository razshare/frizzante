package workspaces

import (
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
)

type Workspace struct {
	Mutex  sync.Mutex
	Items  []*components.Component
	Width  int
	Height int
}
