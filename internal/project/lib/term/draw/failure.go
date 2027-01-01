package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Failure(thm console.Theme, val any) string {
	return Message(thm.Danger, thm.DangerDark, thm.Danger, "FAILURE", fmt.Sprintf("%s", val))
}
