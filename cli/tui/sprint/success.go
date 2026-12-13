package sprint

import (
	"fmt"

	"github.com/razshare/frizzante/v2/cli/tui/console"
)

func Success(theme console.Theme, value any) string {
	return Message(theme.Success, theme.SuccessDark, theme.Success, "SUCCESS", fmt.Sprintf("%s", value))
}
