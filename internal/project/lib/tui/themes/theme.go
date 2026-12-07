package themes

import "image/color"

type Theme struct {
	Primary   color.RGBA
	Secondary color.RGBA
	UserInput color.RGBA
	Hint      color.RGBA
	Tip       color.RGBA
	Info      color.RGBA
	Success   color.RGBA
	Warning   color.RGBA
	Danger    color.RGBA
}
