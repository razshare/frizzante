package program

import (
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/history"
)

var State struct {
	History         []history.Item
	Mutex           sync.Mutex
	QueuedEvent     *events.Event
	PendingMessages map[string]string
	MenuInput       struct {
		Quit   bool
		Active bool
		Value  chan string
		Id     string
	}
}
