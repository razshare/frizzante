package apps

import (
	"os"
	"sync"
	"syscall"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

type App struct {
	Terminal   syscall.Termios
	Dispatcher chan events.Event
	Mutex      sync.Mutex
	Stop       chan struct{}
	Content    []string
	Height     int
	Width      int
	Stdout     *os.File
	Stdin      *os.File
}
