package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Info(theme console.Theme, value any) string {
	return Message(theme.Info, theme.InfoDark, theme.Info, " INFO  ", fmt.Sprintf("%s", value))
}
