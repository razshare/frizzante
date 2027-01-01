package draw

import (
	"fmt"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

func Success(thm console.Theme, val any) string {
	return Message(thm.Success, thm.SuccessDark, thm.Success, "SUCCESS", fmt.Sprintf("%s", val))
}
