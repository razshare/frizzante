package program

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Info(theme themes.Theme, args ...any) {
	Log(console.Info(theme, args...))
}
