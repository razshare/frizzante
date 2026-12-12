package histories

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Errorf(history *History, theme console.Theme, format string, args ...any) {
	Error(history, theme, fmt.Sprintf(format, args...))
}
