//go:build windows

package console

import (
	"os"

	"golang.org/x/sys/windows"
)

func Raw(in *os.File) (rst func() error, err error) {
	handle := windows.Handle(in.Fd())
	var old uint32
	if err = windows.GetConsoleMode(handle, &old); err != nil {
		return
	}
	cur := old
	cur &^= windows.ENABLE_PROCESSED_INPUT |
		windows.ENABLE_LINE_INPUT |
		windows.ENABLE_ECHO_INPUT
	if err = windows.SetConsoleMode(handle, cur); err != nil {
		return
	}
	rst = func() error {
		return windows.SetConsoleMode(handle, old)
	}
	return
}
