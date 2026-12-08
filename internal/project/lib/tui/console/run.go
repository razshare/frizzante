package console

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/escapes"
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
	const MoveToTopLeft = "\033[H"
	const UseAlternate = "\x1b[?1049h"
	const UseOriginal = "\x1b[?1049l"
	const ClearUntilEnd = "\033[0J"
	const HideCursor = "\033[?25l"
	const ShowCursor = "\033[?25h"
	//const MouseReportEnable = "\033[?1000h\033[?1006h"
	//const MouseReportDisable = "\033[?1000l\033[?1006l"
	const MoveToColumnStart = "\x1b[1G"
	const ClearLine = "\x1b[2K"
	_, _ = out.WriteString(UseAlternate)
	_, _ = out.WriteString(MoveToTopLeft)
	defer func() { _, _ = out.WriteString(UseOriginal) }()
	//_, _ = out.WriteString(HideCursor)
	//defer func() { _, _ = out.WriteString(ShowCursor) }()
	var ansiRegex = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
	var builder strings.Builder
	var counter int
	var old []string
	var height int
	_ = old
	var render Render = func(event *events.Event, content string) {
		var current []string
		var followsCr bool
		defer func() {
			old = current
			height = event.Height
			builder.Reset()
		}()
		for _, character := range content {
			if character == '\n' {
				if !followsCr {
					builder.WriteRune('\r')
				}
				builder.WriteRune(character)
				line := builder.String()
				lineLength := len(line)
				current = append(current, line[:lineLength-2])
				builder.Reset()
				continue
			}
			builder.WriteRune(character)
			followsCr = character == '\r'
		}
		var offset int
		if offset = len(current) - event.Height; offset < 0 {
			offset = 0
		}
		_ = offset
		builder := out
		builder.WriteString("\r")
		builder.WriteString(MoveToTopLeft)
		for index := 0; index < len(current); index++ {
			if index < offset {
				value := current[index]
				if sequences := strings.Join(ansiRegex.FindAllString(value, -1), ""); sequences != "" {
					builder.WriteString(sequences)
				}
				continue
			}
			value := current[index]
			var expected string
			if index < len(old) {
				expected = old[index]
			}
			if changed := value != expected || height != event.Height || offset > 0; changed {
				if counter <= 0 {
					builder.WriteString(ClearLine)
					builder.WriteString(value)
				}
			}
			if index+1 < len(current) {
				builder.WriteString(MoveToColumnStart)
				builder.WriteString(escapes.MoveDown(1))
			} else {
				builder.WriteString(MoveToColumnStart)
				builder.WriteString(escapes.MoveRight(event.Width))
			}
		}
		builder.WriteString(ClearUntilEnd)
		//_, _ = out.WriteString(builder.String())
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
	handler(next, ticker)
	mut.Lock()
	stop = true
	mut.Unlock()
	return
}
