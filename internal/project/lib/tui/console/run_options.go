package console

import (
	"os"
)

type RunOptions struct {
	In      *os.File
	Out     *os.File
	Handler func(next Next)
}
