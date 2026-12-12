package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Successf(history *History, theme console.Theme, format string, args ...any) {
	Success(history, theme, fmt.Sprintf(format, args...))
}
