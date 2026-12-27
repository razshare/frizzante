//go:build !windows && !unix

package console

import (
	"errors"
	"os"
)

func Raw(in *os.File) (rst func() error, err error) {
	err = errors.New("raw mode not implemented for the current platform")
	return
}
