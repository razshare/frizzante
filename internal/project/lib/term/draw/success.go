package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Success(theme console.Theme, value any) string {
	return Message(theme.Success, theme.SuccessDark, theme.Success, "SUCCESS", fmt.Sprintf("%s", value))
}
