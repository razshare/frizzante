package console

import (
	"os"
)

type AppStartOptions struct {
	In    *os.File
	Out   *os.File
	Theme Theme
}
