package console

import (
	"fmt"
	"image/color"
)

func Foreground(value color.RGBA) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", value.R, value.G, value.B)
}
