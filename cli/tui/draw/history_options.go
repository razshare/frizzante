package draw

import (
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/windows"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
)

type HistoryOptions struct {
	Title    string
	Disabled bool
	Pointer  string
	Theme    console.Theme
	Height   int
	Position int
	Lines    []HistoryItemLine
	Previous stores.Store[windows.Window[HistoryItemLine]]
}
