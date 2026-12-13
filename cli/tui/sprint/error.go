package sprint

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Error(theme console.Theme, value any) string {
	return Message(theme.Danger, theme.DangerDark, theme.Danger, "ERROR", fmt.Sprintf("%s", value))
}
