package history

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/term/components"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

type Component struct {
	components.Component
	Failure console.Failure
	Success console.Success
	Info    console.Info
	Tip     console.Tip
	Warning console.Warning
	Focus   func()
	Blur    func()
}
