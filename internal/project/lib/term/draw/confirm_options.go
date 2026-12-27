package draw

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
)

type ConfirmOptions struct {
	Title       string
	Theme       console.Theme
	RenderTitle func(val string) string
	RenderValue func(val bool) string
	Width       int
	Value       bool
	Filler      string
}
