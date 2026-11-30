package console

import (
	"fmt"
	"image/color"
)

func Background(value color.RGBA) string {
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", value.R, value.G, value.B)
}
