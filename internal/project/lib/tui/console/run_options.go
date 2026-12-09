package console

import (
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type RunOptions struct {
	In      *os.File
	Out     *os.File
	Handler func(next Next, consumer chan<- events.Event, render Render)
}
