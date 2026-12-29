package main

import (
	_ "embed"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/ui"
)

//go:embed logo.txt
var l string

func main() {
	t := console.Theme{
		Primary:      colors.HexToRgba("#FF5F00"),
		Secondary:    colors.HexToRgba("#FF8700"),
		UserInput:    colors.HexToRgba("#ccd1c7"),
		Hint:         colors.HexToRgba("#605b5b"),
		Tip:          colors.HexToRgba("#C20042"),
		TipLight:     colors.HexToRgba("#FF94B9"),
		TipDark:      colors.HexToRgba("#47192A"),
		Info:         colors.HexToRgba("#80CBC4"),
		InfoLight:    colors.HexToRgba("#d2fffa"),
		InfoDark:     colors.HexToRgba("#202D42"),
		Success:      colors.HexToRgba("#40A365"),
		SuccessLight: colors.HexToRgba("#C7FFDC"),
		SuccessDark:  colors.HexToRgba("#203825"),
		Warning:      colors.HexToRgba("#ff9900"),
		WarningLight: colors.HexToRgba("#FFDDA8"),
		WarningDark:  colors.HexToRgba("#31200e"),
		Danger:       colors.HexToRgba("#F54927"),
		DangerLight:  colors.HexToRgba("#FFBEB3"),
		DangerDark:   colors.HexToRgba("#612A1F"),
	}
	ui.Menu("ui", func(sco ui.MenuScope) ui.MenuConfiguration {
		tik := sco.Ticker
		intr := sco.Interactive
		cod := sco.Code
		foc := sco.Focus
		ctx := sco.Context
		can := sco.Cancel
		_ = intr
		_ = cod
		_ = foc
		_ = ctx
		_ = can
		return ui.MenuConfiguration{
			Logo:  l,
			Theme: t,
			In:    os.Stdin,
			Out:   os.Stdout,
			Init: func(h *history.Component, i *input.Component) []*menu.Item {
				return []*menu.Item{
					{
						Id:     "cats",
						Render: func() string { return "cats" },
						OnActivate: func() {
							if i.Confirm("cats?") {
								h.Success("cats!")
							} else {
								h.Failure("no cats...")
							}
							go tik()
						},
					},
					{
						Id:     "focus history",
						Render: func() string { return "focus history" },
						OnActivate: func() {
							foc.Set("history")
							go tik()
						},
					},
				}
			},
		}
	})
}
