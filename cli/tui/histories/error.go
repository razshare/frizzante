package histories

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/sprint"
)

func Error(history *History, theme console.Theme, args ...any) {
	Add(history, sprint.Error(theme, args...))
}
