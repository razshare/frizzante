package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Info(thm console.Theme, val any) string {
	return Message(thm.Info, thm.InfoDark, thm.Info, " INFO  ", fmt.Sprintf("%s", val))
}
