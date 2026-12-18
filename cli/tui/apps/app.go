package apps

import (
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/razshare/frizzante/v2/cli/tui/events"
)

type App struct {
	Refresh    time.Duration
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
