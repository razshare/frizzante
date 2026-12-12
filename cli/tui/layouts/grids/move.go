package grids

import (
	"weak"

	"github.com/razshare/frizzante/v2/cli/tui/components"
)

func Move(grid *Grid, position Point, component components.Component) components.Component {
	grid.Positions[weak.Make(&component)] = position
	return component
}
