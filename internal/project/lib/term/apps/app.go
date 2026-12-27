package apps

import (
	"os"
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/events"
)

type App struct {
	Reset      func() error
	Dispatcher chan events.Event
	Mutex      sync.Mutex
	Stop       chan struct{}
	Content    []string
	Height     int
	Width      int
	Stdout     *os.File
	Stdin      *os.File
}
