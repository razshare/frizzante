package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Success(theme themes.Theme, args ...any) {
	Log(console.Success(theme, args...))
}
