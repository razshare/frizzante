package console

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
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
	_, _ = out.WriteString(Hide)
	defer func() { _, _ = out.WriteString(Show) }()
	var builderInput strings.Builder
	var builderNormalized strings.Builder
	var previousHeight int
	var ansiRegex = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
	var renderFunction Render = func(event *events.Event) {
		var followsCarriageReturn bool
		var content = builderInput.String()
		defer builderInput.Reset()
		defer builderNormalized.Reset()
		defer builderInput.Reset()
		for _, character := range content {
			if character == LineFeed && !followsCarriageReturn {
				builderNormalized.WriteRune(CarriageReturn)
			}
			builderNormalized.WriteRune(character)
			followsCarriageReturn = character == CarriageReturn
		}
		frame := strings.TrimSpace(builderNormalized.String())
		lines := strings.Split(frame, "\r\n")
		height := len(lines)
		delta := height - event.Height
		var prefix []string
		if delta > 0 {
			prefix = lines[:delta]
			lines = lines[delta:]
		}
		_, _ = out.WriteString(string(CarriageReturn))
		if event.Type != events.EventTypeStart && previousHeight > 0 {
			_, _ = out.WriteString(MoveUp(previousHeight - 1))
		}
		_, _ = out.WriteString(ClearUntilEnd)
		for _, line := range prefix {
			if sequences := strings.Join(ansiRegex.FindAllString(line, -1), ""); sequences != "" {
				_, _ = out.WriteString(sequences)
			}
		}
		_, _ = out.WriteString(strings.Join(lines, "\r\n"))
		previousHeight = height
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
	var prefixCtrl = []byte(Ctrl)
	var prefixShift = []byte(Shift)
	var event events.Event
	event.Render = func() { renderFunction(&event) }
	event.Builder = &builderInput
	event.Ticker = ticker
	var next Next = func() events.Event {
		defer ticker.Stop()
		defer clear(event.Data)
		if !started {
			started = true
			event.Type = events.EventTypeStart
			event.Width, event.Height, _ = term.GetSize(out.Fd())
			return event
		}
		var inspector int
		var usingModifierCtrl bool
		var usingModifierShift bool
		select {
		case <-ticker.C:
			event.Type = events.EventTypeTick
			event.Width, event.Height, _ = term.GetSize(out.Fd())
		case event.Data = <-data:
			event.Width, event.Height, _ = term.GetSize(out.Fd())
			if usingModifierCtrl = bytes.HasPrefix(event.Data, prefixCtrl); usingModifierCtrl {
				event.Data[2] = event.Data[5]
				for index := 3; index < len(event.Data); index++ {
					event.Data[index] = 0
				}
			}
			usingModifierShift = bytes.HasPrefix(event.Data, prefixShift)
			for _, item := range event.Data {
				inspector += int(item)
			}
			if event.Data[0] == 13 && inspector == 13 {
				event.Data[0] = LineFeed
				event.Data = append([]byte{CarriageReturn}, event.Data[:9]...)
			} else {
				if !usingModifierCtrl && event.Data[0] >= 1 && event.Data[0] <= 26 {
					usingModifierCtrl = true
					event.Data[0] = event.Data[0] + 'a' - 1
				}
				if !usingModifierShift {
					usingModifierShift = event.Data[0] >= 'A' && event.Data[0] <= 'Z'
				}
			}
			if usingModifierCtrl {
				event.Type = events.EventTypeModifierCtrl
			} else if usingModifierShift {
				event.Type = events.EventTypeModifierShift
			} else {
				event.Type = events.EventTypeText
			}
		}
		return event
	}
	handler(next)
	mut.Lock()
	stop = true
	mut.Unlock()
	return
}
