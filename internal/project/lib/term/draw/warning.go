package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Warning(thm console.Theme, val any) string {
	return Message(thm.Warning, thm.WarningDark, thm.Warning, "WARNING", fmt.Sprintf("%s", val))
}
