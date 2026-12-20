package apps

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"github.com/razshare/frizzante/v2/cli/tui/events"
)

// New creates a new tui app.
func New(dis chan events.Event, in, out *os.File) (app *App, err error) {
	fd := int(in.Fd())
	var eno syscall.Errno
	var ost syscall.Termios
	if _, _, eno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&ost)),
	); eno != 0 {
		err = fmt.Errorf("syscall to ioctl failed with code %d", eno)
		return
	}
	nst := ost
	nst.Iflag &^= syscall.IXON |
		syscall.IXOFF |
		syscall.ICRNL |
		syscall.INLCR |
		syscall.IGNCR |
		syscall.BRKINT |
		syscall.PARMRK |
		syscall.ISTRIP |
		syscall.INPCK
	nst.Oflag &^= syscall.OPOST
	nst.Lflag &^= syscall.ICANON |
		syscall.ECHO |
		syscall.ECHOE |
		syscall.ECHOK |
		syscall.ECHONL |
		syscall.ISIG |
		syscall.IEXTEN
	nst.Cflag &^= syscall.CSIZE | syscall.PARENB
	nst.Cflag |= syscall.CS8
	nst.Cc[syscall.VMIN] = 1
	nst.Cc[syscall.VTIME] = 0
	if _, _, eno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&nst)),
	); eno != 0 {
		err = fmt.Errorf("syscall to ioctl failed with code %d", eno)
		return
	}
	const MoveToTopLeft = "\033[H"
	const UseAlternate = "\x1b[?1049h"
	const HideCursor = "\033[?25l"
	_, _ = out.WriteString(UseAlternate)
	_, _ = out.WriteString(MoveToTopLeft)
	_, _ = out.WriteString(HideCursor)
	app = &App{
		Dispatcher: dis,
		Stop:       make(chan struct{}),
		Terminal:   ost,
		Stdout:     out,
		Stdin:      in,
	}
	var end bool
	go func() {
		<-app.Stop
		end = true
	}()
	go func() {
		for {
			app.Mutex.Lock()
			if end {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			d := make([]byte, 9)
			_, _ = in.Read(d)
			app.Mutex.Lock()
			if end {
				app.Mutex.Unlock()
				_, _ = out.WriteString("\r\n")
				return
			}
			app.Mutex.Unlock()
			dis <- events.Event{Type: events.EventTypeData, Data: d}
		}
	}()
	go func() { dis <- events.Event{Type: events.EventTypeStart} }()
	return
}
