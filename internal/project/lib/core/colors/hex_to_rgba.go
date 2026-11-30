package colors

import (
	"image/color"
	"strconv"
	"strings"
)

func HexToRgba(hex string) color.RGBA {
	trimmed := strings.TrimPrefix(hex, "#")
	result, _ := strconv.ParseUint(trimmed, 16, 24)
	if len(trimmed) > 6 {
		value := color.RGBA{
			R: uint8(result >> 24),
			G: uint8(result >> 16),
			B: uint8(result >> 8),
			A: uint8(result),
		}
		return value
	}
	value := color.RGBA{
		R: uint8(result >> 16),
		G: uint8(result >> 8),
		B: uint8(result),
	}
	return value
}
