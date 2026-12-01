package console

import (
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type RenderOptions struct {
	Event events.Event
	Out   *os.File
}
