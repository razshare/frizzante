package grids

import (
	"weak"

	"github.com/razshare/frizzante/v2/cli/tui/components"
	"github.com/razshare/frizzante/v2/cli/tui/layouts"
)

type Grid struct {
	layouts.Layout
	Positions map[weak.Pointer[components.Component]]Point
}
