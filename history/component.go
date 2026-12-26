package history

import (
	"github.com/razshare/frizzante/v2/components"
	"github.com/razshare/frizzante/v2/console"
)

type Component struct {
	components.Component
	Failure console.Failure
	Success console.Success
	Info    console.Info
	Tip     console.Tip
	Warning console.Warning
}
