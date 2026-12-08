package inputs

import (
	"time"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/themes"
)

type Options struct {
	Id            string
	Theme         themes.Theme
	Event         events.Event
	Ticker        *time.Ticker
	OnTitleRender func(title string) string
	OnValueRender func(value string) string
	OnActivate    func(value string)
	OnDeactivate  func()
}
