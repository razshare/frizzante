package draw

import "github.com/razshare/frizzante/v2/internal/project/lib/term/console"

type TextInputOptions struct {
	Title       string
	Theme       console.Theme
	RenderTitle func(title string) string
	RenderValue func(value string) string
	Width       int
	Prefix      string
	Suffix      string
	Value       string
	Filler      string
}
