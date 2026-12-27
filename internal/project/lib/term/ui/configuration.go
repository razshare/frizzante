package ui

import (
	"context"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
)

type Configuration struct {
	In            *os.File
	Out           *os.File
	Theme         console.Theme
	Cancel        stores.Store[context.CancelFunc]
	Focus         stores.Store[string]
	Items         func(h *history.Component, i *input.Component) []*menu.Item
	Logo          string
	Width         int
	DumpEvent     bool
	MenuHeight    int
	HistoryHeight int
}
