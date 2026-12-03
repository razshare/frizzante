package console

import (
	"bytes"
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
	delay := options.Delay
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
	//_, _ = out.WriteString(UseAlternate)
	//defer func() { _, _ = out.WriteString(UseOriginal) }()
	//_, _ = out.WriteString(SavePosition)
	//_, _ = out.WriteString(Hide)
	//defer func() { _, _ = out.WriteString(Show) }()
	_, _ = out.WriteString(MouseReportEnable)
	defer func() { _, _ = out.WriteString(MouseReportDisable) }()
	var builderInput strings.Builder
	var builderNormalized strings.Builder
	var renderFunction Render = func(event events.Event) {
		var followsCarriageReturn bool
		var content = builderInput.String()
		defer builderInput.Reset()
		defer builderNormalized.Reset()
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
		if delta > 0 {
			lines = lines[delta:]
		}
		if event.Type != events.EventTypeStart && height > 0 {
			_, _ = out.WriteString(string(CarriageReturn))
			_, _ = out.WriteString(MoveUp(height - 1))
			_, _ = out.WriteString(ClearUntilEnd)
		}
		_, _ = out.WriteString(strings.Join(lines, "\r\n"))
	}
	var stop bool
	var mut sync.Mutex
	data := make(chan []byte)
	ticker := time.NewTicker(delay)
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
	var next Next = func() (event events.Event, render func(event events.Event)) {
		render = renderFunction
		event.Builder = &builderInput
		if !started {
			started = true
			event.Type = events.EventTypeStart
			event.Width, event.Height, _ = term.GetSize(out.Fd())
			//ticker.Reset(delay)render(event)
			return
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
		return
	}
	handler(next)
	mut.Lock()
	stop = true
	mut.Unlock()
	return
}
