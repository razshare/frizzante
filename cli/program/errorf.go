package program

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Errorf(theme themes.Theme, format string, args ...any) {
	Error(theme, fmt.Sprintf(format, args...))
}
