package console

import (
	"os"
	"strings"
)

type App struct {
	Builder *strings.Builder
	Out     *os.File
	Height  int
}
