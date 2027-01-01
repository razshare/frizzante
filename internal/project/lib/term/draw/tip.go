package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Tip(thm console.Theme, val any) string {
	return Message(thm.Tip, thm.TipDark, thm.Tip, "  TIP  ", fmt.Sprintf("%s", val))
}
