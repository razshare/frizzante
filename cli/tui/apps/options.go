package apps

import (
	"os"
)

type Options struct {
	In  *os.File
	Out *os.File
}
