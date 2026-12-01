package text

import (
	"fmt"
	colors "image/color"
)

func WithBackground(color colors.RGBA, text string) string {
	return fmt.Sprintf("\033[0m\033[48;2;%d;%d;%dm%s\033[0m", color.R, color.G, color.B, text)
}
