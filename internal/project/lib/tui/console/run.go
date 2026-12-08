package console

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
)

// Run runs a new console application.
func Run(options RunOptions) (err error) {
	in := options.In
	out := options.Out
	handler := options.Handler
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
	defer func() {
		if _, _, errLocal := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(fd),
			uintptr(syscall.TCSETS),
			uintptr(unsafe.Pointer(&oldState)),
		); errLocal != 0 {
			errors.Join(err, errLocal)
		}
	}()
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
	//_, _ = out.WriteString(Hide)
	//defer func() { _, _ = out.WriteString(Show) }()
	//var previousHeight int
	//var ansiRegex = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
	//_ = previousHeight
	//_ = ansiRegex
	var previousVisible []string
	var previousInvisible []string
	var render Render = func(event *events.Event, content string) {
		var lines []string
		var followsCarriageReturn bool
		var builder strings.Builder
		var currentVisible []string
		var currentInvisible []string
		var frame string
		defer func() {
			previousVisible = currentVisible
			previousInvisible = currentInvisible
		}()
		for _, character := range content {
			if character == LineFeed {
				if !followsCarriageReturn {
					builder.WriteRune(CarriageReturn)
				}
				builder.WriteRune(character)
				line := builder.String()
				lineLength := len(line)
				lines = append(lines, line[:lineLength-2])
				builder.Reset()
				continue
			}
			builder.WriteRune(character)
			followsCarriageReturn = character == CarriageReturn
		}
		currentVisibleLength := min(event.Height, len(lines)-len(previousInvisible))
		currentVisibleOffset := len(lines) - currentVisibleLength
		currentVisible = lines[currentVisibleOffset:]
		currentInvisible = lines[:currentVisibleOffset]
		out.WriteString(string(CarriageReturn))
		if event.Type != events.EventTypeStart {
			out.WriteString(MoveUp(len(previousVisible) - 1))
			out.WriteString(ClearUntilEnd)
			offset := len(lines) - len(currentVisible)
			frame = strings.Join(lines[offset:], "\r\n")
		} else {
			frame = strings.Join(lines, "\r\n")
		}
		out.WriteString(frame)
	}
	var stop bool
	var mut sync.Mutex
	data := make(chan []byte)
	ticker := time.NewTicker(1 * time.Minute)
	ticker.Stop()
	go func() {
		for {
			mut.Lock()
			if stop {
				mut.Unlock()
				return
			}
			mut.Unlock()
			dataLocal := make([]byte, 9)
			_, _ = in.Read(dataLocal)
			data <- dataLocal
		}
	}()
	var started bool
	var event events.Event
	event.Ticker = ticker
	var next Next = func() (events.Event, Render) {
		clear(event.Data)
		if !started {
			started = true
			event.Type = events.EventTypeStart
			event.Width, event.Height, _ = term.GetSize(out.Fd())
			return event, render
		}
		select {
		case <-ticker.C:
			event.Type = events.EventTypeTick
			event.Width, event.Height, _ = term.GetSize(out.Fd())
			ticker.Stop()
		case event.Data = <-data:
			event.Type = events.EventTypeData
			event.Width, event.Height, _ = term.GetSize(out.Fd())
		}
		return event, render
	}
	handler(next)
	mut.Lock()
	stop = true
	mut.Unlock()
	return
}
