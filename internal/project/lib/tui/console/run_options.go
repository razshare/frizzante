package console

import (
	"os"
	"time"
)

type RunOptions struct {
	In      *os.File
	Out     *os.File
	Delay   time.Duration
	Handler func(next Next)
}
