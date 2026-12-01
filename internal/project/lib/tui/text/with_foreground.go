package text

import (
	"fmt"
	colors "image/color"
)

func WithForeground(color colors.RGBA, text string) string {
	return fmt.Sprintf("\033[0m\033[38;2;%d;%d;%dm%s\033[0m", color.R, color.G, color.B, text)
}
