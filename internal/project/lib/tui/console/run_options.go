package console

import (
	"os"
	"time"
)

type RunOptions struct {
	In      *os.File
	Out     *os.File
	Handler func(next Next, ticker *time.Ticker)
}
