package draw

import "github.com/razshare/frizzante/v2/tui/console"

type BoxOptions struct {
	Value      string
	Theme      console.Theme
	BorderType BoxType
	ValueType  BoxType
}
