package sprint

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Warning(theme console.Theme, value any) string {
	return Message(theme.Warning, theme.WarningDark, theme.Warning, "WARNING", fmt.Sprintf("%s", value))
}
