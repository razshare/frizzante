package ui

import (
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
)

type MenuConfiguration struct {
	In            *os.File
	Out           *os.File
	Theme         console.Theme
	Logo          string
	Width         int
	DumpEvent     bool
	MenuHeight    int
	HistoryHeight int
	Alias         func(val string) (id string)
	Init          func(
		h *history.Component,
		i *input.Component,
	) []*menu.Item
}
