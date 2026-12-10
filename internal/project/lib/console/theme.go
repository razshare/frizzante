package console

import "image/color"

type Theme struct {
	Primary      color.RGBA
	Secondary    color.RGBA
	UserInput    color.RGBA
	Hint         color.RGBA
	Tip          color.RGBA
	TipLight     color.RGBA
	TipDark      color.RGBA
	Info         color.RGBA
	InfoLight    color.RGBA
	InfoDark     color.RGBA
	Success      color.RGBA
	SuccessLight color.RGBA
	SuccessDark  color.RGBA
	Warning      color.RGBA
	WarningLight color.RGBA
	WarningDark  color.RGBA
	Danger       color.RGBA
	DangerLight  color.RGBA
	DangerDark   color.RGBA
}
