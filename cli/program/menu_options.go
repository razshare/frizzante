package program

import (
	"embed"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

type MenuOptions struct {
	Args  []string
	Flags Flags
	Event events.Event
	Theme themes.Theme
	Efs   embed.FS
}
