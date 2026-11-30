package colors

import (
	"fmt"
	"image/color"
	"strings"
)

func RgbaToHex(rgba color.RGBA) string {
	if rgba.A == 0 {
		return strings.ToLower(fmt.Sprintf("#%02X%02X%02X", rgba.R, rgba.G, rgba.B))
	}
	return strings.ToLower(fmt.Sprintf("#%02X%02X%02X%02X", rgba.R, rgba.G, rgba.B, rgba.A))
}
