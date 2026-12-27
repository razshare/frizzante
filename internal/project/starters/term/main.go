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
	foc := stores.New("")
	cmd := stores.New("")
	ctx, can := context.WithCancel(context.Background())
	c := stores.New(ctx)
	e := stores.New(can)
	ui.Start(func(opt ui.Options) ui.Configuration {
		tik := opt.Ticker
		intr := opt.Interactive
		cod := opt.Code
		_ = intr
		_ = cod
		_ = foc
		_ = c
		return ui.Configuration{
			Cancel: e,
			Logo:   l,
			Theme:  t,
			Focus:  foc,
			In:     os.Stdin,
			Out:    os.Stdout,
			Items: func(h *history.Component, i *input.Component) []*menu.Item {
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
