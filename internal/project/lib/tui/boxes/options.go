package boxes

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"

type Options struct {
	Value      string
	Theme      themes.Theme
	BorderType Type
	ValueType  Type
}
