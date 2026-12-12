package histories

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/sprint"
)

func Error(history *History, theme console.Theme, args ...any) {
	Add(history, sprint.Error(theme, args...))
}
