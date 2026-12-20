//go:build alpha

package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/razshare/frizzante/v2/cli/extensions"
	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/logo"
	"github.com/razshare/frizzante/v2/cli/program/menu"
	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/apps"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/events"
	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/cli/tui/input"
	"github.com/razshare/frizzante/v2/cli/tui/layouts/stacks"
	"github.com/razshare/frizzante/v2/cli/tui/screens"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/stores"
	flag "github.com/spf13/pflag"
)

//go:embed logo.txt
//go:embed version
//go:embed internal/project
//go:embed internal/project/.gitignore
//go:embed internal/project/.air.toml
//go:embed internal/project/.zed/debug.json
//go:embed internal/project/.vscode/launch.json
//go:embed internal/project/.vscode/tasks.json
//go:embed internal/project/app/.gitignore
//go:embed internal/project/app/.npmrc
//go:embed internal/project/app/.prettierrc
//go:embed internal/project/app/.prettierignore
var efs embed.FS
var in = os.Stdin
var out = os.Stdout
var thm = console.Theme{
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
	WarningDark:  colors.HexToRgba("#574737"),
	Danger:       colors.HexToRgba("#F54927"),
	DangerLight:  colors.HexToRgba("#FFBEB3"),
	DangerDark:   colors.HexToRgba("#612A1F"),
}
var flg = program.Flags{
	Go:           flag.StringP("go", "", fmt.Sprintf("go%s", extensions.Find()), "sets the go binary file location"),
	Air:          flag.StringP("air", "", filepath.Join(".gen", "air", fmt.Sprintf("air%s", extensions.Find())), "sets the air binary file location"),
	Bun:          flag.StringP("bun", "", filepath.Join(".gen", "bun", fmt.Sprintf("bun%s", extensions.Find())), "sets the bun binary file location"),
	Sqlc:         flag.StringP("sqlc", "", filepath.Join(".gen", "sqlc", fmt.Sprintf("sqlc%s", extensions.Find())), "sets the sqlc binary file location"),
	SqlcYaml:     flag.StringP("sqlc-yaml", "", "", "sets the sqlc configuration file location"),
	Tags:         flag.StringP("tags", "", "", "sets build tags"),
	Database:     flag.StringP("database", "", "", "sets the database connection string; used for running migrations and snapshots"),
	DatabaseType: flag.StringP("database-type", "", "", "sets the type of database to use; currently only sqlite is supported"),
	Context:      flag.StringP("context", "", "js", "sets the context; used with <frizzante add>; currently only \"js\" context is supported"),
	Output:       flag.StringP("output", "o", filepath.Join(".gen", "bin"), "sets the output directory of the build process"),
	Strict:       flag.BoolP("strict", "s", false, "enables strict mode; program will stop if any required arguments or flags are missing; useful in ci/cd pipelines"),
	Incremental:  flag.BoolP("incremental", "", false, "enables incremental mode for svelte-check"),
}
var scr = screens.New()
var stk = stacks.New()
var foc = stores.New("")
var msg = stores.New("")
var dis = make(chan events.Event, 1)
var tik events.Ticker = func() { events.Tick(dis) }
var mnu = menu.New(tik, thm, efs, flg, hst, inp, foc, msg)
var hst = history.New(tik, thm, 5, foc, msg)
var inp = input.New(tik, thm)
var lgo = logo.New(thm)

func main() {
	var err error
	var app *apps.App
	if app, err = apps.New(dis, in, out); err != nil {
		log.Fatal(err)
	}
	animations.Register("pointer", 1*time.Second, "▶", "▷")
	animations.Register("spinner", 300*time.Millisecond, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
	animations.Register("spinner/slow", 2*time.Second, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
	screens.Append(scr, &lgo.Component)
	screens.Append(scr, &hst.Component)
	screens.Append(scr, &mnu.Component)
	screens.Append(scr, &inp.Component)
	apps.Start(app, dis, scr, stk.Layout)
	apps.Stop(app)
}
