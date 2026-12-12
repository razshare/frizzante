package apps

import (
	"errors"
	"syscall"
	"unsafe"
)

func Stop(app *App) {
	const UseOriginal = "\x1b[?1049l"
	const ShowCursor = "\033[?25h"
	fd := int(app.Stdin.Fd())
	oldState := app.Terminal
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
