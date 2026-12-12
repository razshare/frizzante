package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Successf(history *History, theme console.Theme, format string, args ...any) {
	Success(history, theme, fmt.Sprintf(format, args...))
}
