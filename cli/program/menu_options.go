package program

import (
	"embed"
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

type MenuOptions struct {
	Args   Args
	Event  events.Event
	Ticker *time.Ticker
	Theme  themes.Theme
	Efs    embed.FS
}
