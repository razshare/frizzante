package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Tipf(history *History, theme console.Theme, format string, args ...any) {
	Tip(history, theme, fmt.Sprintf(format, args...))
}
