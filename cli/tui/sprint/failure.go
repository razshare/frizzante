package sprint

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Failure(theme console.Theme, value any) string {
	return Message(theme.Danger, theme.DangerDark, theme.Danger, "FAILURE", fmt.Sprintf("%s", value))
}
