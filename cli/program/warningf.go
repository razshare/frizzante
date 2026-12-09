package program

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Warningf(theme themes.Theme, format string, args ...any) {
	Warning(theme, fmt.Sprintf(format, args...))
}
