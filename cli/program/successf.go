package program

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

func Successf(theme themes.Theme, format string, args ...any) {
	Success(theme, fmt.Sprintf(format, args...))
}
