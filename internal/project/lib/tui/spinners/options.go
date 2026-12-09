package spinners

import (
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

type Options struct {
	Id        string
	Frames    []string
	Theme     themes.Theme
	OnDrawEnd func()
	Messages  map[string]string
}
