package console

import (
	"fmt"
	colors "image/color"
)

func ColorBackground(color colors.RGBA) string {
	if color.R <= 0 && color.G <= 0 && color.B <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", color.R, color.G, color.B)
}
