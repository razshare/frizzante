package draw

import (
	"fmt"
	colors "image/color"
)

func Color(val colors.RGBA) string {
	if val.R <= 0 && val.G <= 0 && val.B <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", val.R, val.G, val.B)
}
