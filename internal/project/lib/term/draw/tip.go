package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Tip(theme console.Theme, value any) string {
	return Message(theme.Tip, theme.TipDark, theme.Tip, "  TIP  ", fmt.Sprintf("%s", value))
}
