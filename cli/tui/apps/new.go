package apps

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"

	"github.com/razshare/frizzante/v2/cli/tui/events"
)

// New creates a new tui app.
func New(in, out *os.File) (app *App, err error) {
	fd := int(in.Fd())
	var errno syscall.Errno
	var oldState syscall.Termios
	if _, _, errno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&oldState)),
	); errno != 0 {
		err = fmt.Errorf("syscall to ioctl failed with code %d", errno)
		return
	}
	newState := oldState
	newState.Iflag &^= syscall.IXON |
		syscall.IXOFF |
		syscall.ICRNL |
		syscall.INLCR |
		syscall.IGNCR |
		syscall.BRKINT |
		syscall.PARMRK |
		syscall.ISTRIP |
		syscall.INPCK
	newState.Oflag &^= syscall.OPOST
	newState.Lflag &^= syscall.ICANON |
		syscall.ECHO |
		syscall.ECHOE |
		syscall.ECHOK |
		syscall.ECHONL |
		syscall.ISIG |
		syscall.IEXTEN
	newState.Cflag &^= syscall.CSIZE | syscall.PARENB
	newState.Cflag |= syscall.CS8
	newState.Cc[syscall.VMIN] = 1
	newState.Cc[syscall.VTIME] = 0
	if _, _, errno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&newState)),
	); errno != 0 {
		err = fmt.Errorf("syscall to ioctl failed with code %d", errno)
		return
	}
	const MoveToTopLeft = "\033[H"
	const UseAlternate = "\x1b[?1049h"
	const HideCursor = "\033[?25l"
	_, _ = out.WriteString(UseAlternate)
	_, _ = out.WriteString(MoveToTopLeft)
	_, _ = out.WriteString(HideCursor)
	app = &App{
		Refresh:    100 * time.Millisecond,
		Stop:       make(chan struct{}),
		Dispatcher: make(chan events.Event, 1),
		Terminal:   oldState,
		Stdout:     out,
		Stdin:      in,
	}
	var stop bool
	go func() {
		<-app.Stop
		stop = true
	}()
	go func() {
		for {
			app.Mutex.Lock()
			if stop {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			data := make([]byte, 9)
			_, _ = in.Read(data)
			app.Mutex.Lock()
			if stop {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			app.Dispatcher <- events.Event{Type: events.EventTypeData, Data: data}
		}
	}()
	go func() { app.Dispatcher <- events.Event{Type: events.EventTypeStart} }()
	return
}
