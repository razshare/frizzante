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
	ost := app.Terminal
	var err error
	if _, _, eno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&ost)),
	); eno != 0 {
		errors.Join(err, eno)
	}
	defer func() {
		_, _ = app.Stdout.WriteString(UseOriginal)
		_, _ = app.Stdout.WriteString(ShowCursor)
	}()
	app.Stop <- struct{}{}
}
