//go:build !unix && !windows

package console

import (
	"errors"
)

func Size(fd uintptr) (w, h int, err error) {
	err = errors.New("terminal size detection not implemented for the current platform")
	return
}
