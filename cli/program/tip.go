package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Tip(theme themes.Theme, args ...any) {
	Log(console.Tip(theme, args...))
}
