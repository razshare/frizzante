package console

import (
	"os"
	"sync"
	"syscall"
	"time"
)

type App struct {
	Input struct {
		Quit   bool
		Active bool
		Value  chan string
		Mutex  sync.Mutex
		Id     string
	}
	History struct {
		Mutex  sync.Mutex
		Items  []HistoryItem
		Active bool
	}
	Spinner struct {
		Mutex    sync.Mutex
		Messages map[string]string
		Active   bool
	}
	Theme            Theme
	OldTerminalState syscall.Termios
	QueuedEvent      *AppEvent
	IncomingEvent    chan AppEvent
	IncomingData     chan []byte
	Mutex            sync.Mutex
	Stop             chan struct{}
	Ticker           *time.Ticker
	Content          []string
	Height           int
	Width            int
	Stdout           *os.File
	Stdin            *os.File
}
