package screens

import (
	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/lists"
)

type Screen struct {
	lists.Async[*components.Component]
	Width  int
	Height int
}
