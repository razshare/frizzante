package sprint

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/console"

type BoxOptions struct {
	Value      string
	Theme      console.Theme
	BorderType BoxType
	ValueType  BoxType
}
