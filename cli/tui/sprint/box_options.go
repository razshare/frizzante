package sprint

import "github.com/razshare/frizzante/v2/cli/tui/console"

type BoxOptions struct {
	Value      string
	Theme      console.Theme
	BorderType BoxType
	ValueType  BoxType
}
