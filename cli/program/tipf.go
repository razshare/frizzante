package program

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Tipf(theme themes.Theme, format string, args ...any) {
	Tip(theme, fmt.Sprintf(format, args...))
}
