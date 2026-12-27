package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Info(theme console.Theme, value any) string {
	return Message(theme.Info, theme.InfoDark, theme.Info, " INFO  ", fmt.Sprintf("%s", value))
}
