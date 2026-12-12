package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Warningf(history *History, theme console.Theme, format string, args ...any) {
	Warning(history, theme, fmt.Sprintf(format, args...))
}
