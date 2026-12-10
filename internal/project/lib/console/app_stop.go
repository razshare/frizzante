package console

import (
	"errors"
	"syscall"
	"unsafe"
)

func AppStop(app *App) {
	const MoveToTopLeft = "\033[H"
	const UseAlternate = "\x1b[?1049h"
	const UseOriginal = "\x1b[?1049l"
	const HideCursor = "\033[?25l"
	const ShowCursor = "\033[?25h"
	fd := int(app.Stdin.Fd())
	oldState := app.OldTerminalState
	var err error
	if _, _, errLocal := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&oldState)),
	); errLocal != 0 {
		errors.Join(err, errLocal)
	}
	defer func() { _, _ = app.Stdout.WriteString(UseOriginal) }()
	defer func() { _, _ = app.Stdout.WriteString(ShowCursor) }()
	app.Stop <- struct{}{}
}
