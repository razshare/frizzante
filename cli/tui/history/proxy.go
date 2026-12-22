package history

import (
	"os"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
)

func Proxy(thm console.Theme, out *os.File) *Component {
	return &Component{
		Failure: func(msg string) {
			_, _ = out.WriteString(draw.Failure(thm, msg) + "\r\n")
		},
		Success: func(msg string) {
			_, _ = out.WriteString(draw.Success(thm, msg) + "\r\n")
		},
		Info: func(msg string) {
			_, _ = out.WriteString(draw.Info(thm, msg) + "\r\n")
		},
		Tip: func(msg string) {
			_, _ = out.WriteString(draw.Tip(thm, msg) + "\r\n")
		},
		Warning: func(msg string) {
			_, _ = out.WriteString(draw.Warning(thm, msg) + "\r\n")
		},
		Message: func(msg string) {
			_, _ = out.WriteString(msg + "\r\n")
		},
	}
}
