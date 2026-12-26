//go:build windows

package console

import "golang.org/x/sys/windows"

func Size(fd uintptr) (w, h int, err error) {
	var inf windows.ConsoleScreenBufferInfo
	if err = windows.GetConsoleScreenBufferInfo(windows.Handle(fd), &inf); err != nil {
		return
	}
	w = int(inf.Window.Right - inf.Window.Left + 1)
	h = int(inf.Window.Bottom - inf.Window.Top + 1)
	return
}
