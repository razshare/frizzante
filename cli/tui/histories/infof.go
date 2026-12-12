package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Infof(history *History, theme console.Theme, format string, args ...any) {
	Info(history, theme, fmt.Sprintf(format, args...))
}
