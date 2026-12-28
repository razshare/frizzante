package main

import (
	"context"
	_ "embed"
	"os"

	"github.com/razshare/frizzante/v2/internal/project/lib/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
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
		Info:         colors.HexToRgba("#0099ff"),
		InfoLight:    colors.HexToRgba("#CFECFF"),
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
	ctx, can := context.WithCancel(context.Background())
	c := stores.New(ctx)
	e := stores.New(can)
	ui.Menu(func(sco ui.MenuScope) ui.MenuConfiguration {
		tik := sco.Ticker
		intr := sco.Interactive
		cod := sco.Code
		foc := sco.Focus
		cmd := sco.Command
		_ = intr
		_ = cod
		_ = foc
		_ = c
		go tik()
		return ui.MenuConfiguration{
			Cancel: e,
			Logo:   l,
			Theme:  t,
			In:     os.Stdin,
			Out:    os.Stdout,
			Init: func(h *history.Component, i *input.Component) []*menu.Item {
				return []*menu.Item{
					{
						Id:     "hello world",
						Render: func() string { return "hello world" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("hello world")
							i.Confirm("hello... world?")
							go tik()
						},
					},
				}
			},
		}
	})
}
