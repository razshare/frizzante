package console

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

type NextFunction func() Event

type RunAppOptions struct {
	Input   *os.File
	Output  *os.File
	Handler func(next NextFunction)
}

// RunApp runs a new console application.
func RunApp(options RunAppOptions) (err error) {
	fd := int(options.Input.Fd())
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
		if _, _, errno = syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(fd),
			uintptr(syscall.TCSETS),
			uintptr(unsafe.Pointer(&oldState)),
		); errno != 0 {
			err = fmt.Errorf("syscall to ioctl failed with code %d", errno)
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
	newState.Cc[syscall.VMIN] = 1
	newState.Cc[syscall.VTIME] = 0
	if _, _, errno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&newState)),
	); errno != 0 {
		err = fmt.Errorf("syscall to ioctl failed with code %d", errno)
	}
	var prefixCtrl = []byte("\x1b[1;5")
	var prefixShift = []byte("\x1b[1;2")
	var usingModifierCtrl bool
	var usingModifierShift bool
	var started = false
	var inspector int
	// var app *App
	// var builder strings.Builder
	// app = &App{Write: func(data []byte) {
	// 	defer builder.Reset()
	// 	var followsCarriage bool
	// 	for _, character := range data {
	// 		if character == '\n' && !followsCarriage {
	// 			builder.WriteRune('\r')
	// 		}
	// 		if character == '\n' {
	// 			app.Height++
	// 		}
	// 		builder.WriteByte(character)
	// 		followsCarriage = character == '\r'
	// 	}
	// 	_, _ = out.WriteString(builder.String())
	// }}
	app := &App{Builder: &strings.Builder{}, Out: options.Output}
	options.Handler(func() Event {
		if !started {
			started = true
			return Event{Type: EventTypeStart, App: app}
		}
		inspector = 0
		usingModifierCtrl = false
		usingModifierShift = false
		event := Event{Data: make([]byte, 9), App: app}
		if _, errorLocal := options.Input.Read(event.Data); errorLocal != nil {
			return Error(errorLocal)
		}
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
			event.Data[0] = '\n'
			event.Data = append([]byte{'\r'}, event.Data[:9]...)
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
			event.Type = EventTypeModifierCtrl
		} else if usingModifierShift {
			event.Type = EventTypeModifierShift
		} else {
			event.Type = EventTypeText
		}
		return event
	})
	return
}
