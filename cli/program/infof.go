package program

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Infof(theme themes.Theme, format string, args ...any) {
	Info(theme, fmt.Sprintf(format, args...))
}
