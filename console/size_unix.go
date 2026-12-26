//go:build unix

package console

import "golang.org/x/sys/unix"

func Size(fd uintptr) (w, h int, err error) {
	var ws *unix.Winsize
	if ws, err = unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ); err != nil {
		return
	}
	w = int(ws.Col)
	h = int(ws.Row)
	return
}
