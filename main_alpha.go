//go:build alpha

package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/razshare/frizzante/v2/cli/extensions"
	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/actions"
	"github.com/razshare/frizzante/v2/cli/program/logo"
	"github.com/razshare/frizzante/v2/cli/program/menu"
	"github.com/razshare/frizzante/v2/cli/tui/animations"
	"github.com/razshare/frizzante/v2/cli/tui/apps"
	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/cli/tui/draw"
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
	Incremental:  flag.BoolP("incremental", "", false, "enables incremental mode for svelte-check"),
}
var scr = screens.New()
var foc = stores.New("")
var msg = stores.New("")
var dis = make(chan events.Event, 1)
var stk *stacks.Stack
var tik = func() { events.Tick(dis) }
var mnu = menu.New(thm, foc, its.Get())
var ctx, can = context.WithCancel(context.Background())
var hst *history.Component
var inp = input.New(tik, thm)
var lgo = logo.New(thm)
var dev = stores.New(false)
var cre = stores.New(false)
var con = stores.New(false)
var ins = stores.New(false)
var upd = stores.New(false)
var mig = stores.New(false)
var bld = stores.New(false)
var pbl = stores.New(false)
var its = stores.New([]draw.MenuItem{
	{
		Id: "create",
		Draw: func() string {
			if cre.Get() {
				return fmt.Sprintf("creating project...%s", animations.Frame("spinner", tik))
			}
			return "create project"
		},
		OnActivate: func(args []string) {
			defer cre.Set(false)
			cre.Set(true)
			var stct bool
			var pnm string
			if count := len(args); (count > 0) && args[0] != "" {
				pnm = args[0]
				stct = true
			} else {
				if pnm = inp.Text("give the project a name"); pnm == "" {
					hst.Failure("project name cannot be empty")
					return
				}
			}
			go tik()
			if !actions.GenerateProject(hst, inp, efs, []string{}, pnm, stct) {
				return
			}
			go tik()
		},
	},
	{
		Id: "dev",
		Draw: func() string {
			if dev.Get() {
				return fmt.Sprintf("dev server started...%s", animations.Frame("spinner/slow", tik))
			}
			return "start dev server"
		},
		OnActivate: func(args []string) {
			if dev.Get() {
				can()
				dev.Set(false)
				return
			}
			dev.Set(true)
			actions.Dev(ctx, hst, *flg.Air, *flg.Bun, efs)
			hst.Info("dev server stopped")
			go tik()
		},
	},
	{
		Id: "configure",
		Draw: func() string {
			if con.Get() {
				return fmt.Sprintf("configuring project...%s", animations.Frame("spinner", tik))
			}
			return "configure"
		},
		OnActivate: func(args []string) {
			defer con.Set(false)
			con.Set(true)
			actions.ConfigureProject(context.Background(), hst, *flg.Tags, *flg.Go, *flg.Bun, *flg.Air)
			go tik()
		},
	},
	{
		Id: "install",
		Draw: func() string {
			if ins.Get() {
				return fmt.Sprintf("installing packages...%s", animations.Frame("spinner", tik))
			}
			return "install"
		},
		OnActivate: func(args []string) {
			defer ins.Set(false)
			ins.Set(true)
			actions.Install(context.Background(), hst, *flg.Go, *flg.Bun)
			go tik()
		},
	},
	{
		Id: "update",
		Draw: func() string {
			if upd.Get() {
				return fmt.Sprintf("updating packages...%s", animations.Frame("spinner", tik))
			}
			return "update"
		},
		OnActivate: func(args []string) {
			defer upd.Set(false)
			upd.Set(true)
			go tik()
			// Noop.
		},
	},
	{
		Id: "migrate",
		Draw: func() string {
			if mig.Get() {
				return fmt.Sprintf("migrating database...%s", animations.Frame("spinner", tik))
			}
			return "migrate"
		},
		OnActivate: func(args []string) {
			defer mig.Set(false)
			mig.Set(true)
			actions.Migrate(context.Background(), hst, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		}},
	{
		Id: "build",
		Draw: func() string {
			if bld.Get() {
				return fmt.Sprintf("building project...%s", animations.Frame("spinner", tik))
			}
			return "build"
		},
		OnActivate: func(args []string) {
			defer bld.Set(false)
			bld.Set(true)
			actions.Build(context.Background(), hst, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		},
	},
	{
		Id: "prebuild",
		Draw: func() string {
			if pbl.Get() {
				return fmt.Sprintf("running prebuild checkpoint...%s", animations.Frame("spinner", tik))
			}
			return "prebuild"
		},
		OnActivate: func(args []string) {
			defer pbl.Set(false)
			pbl.Set(true)
			actions.Prebuild(context.Background(), hst, *flg.Tags, *flg.Go, *flg.Bun, *flg.Output)
			go tik()
		},
	},
	{
		Id:   "history",
		Draw: func() string { return "history" },
		OnActivate: func(_ []string) {
			foc.Set("history")
			go tik()
		},
	},
})

func main() {
	flag.Parse()
	var cmd string
	var args []string
	if args = flag.Args(); len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}
	if cmd != "" {
		tik = func() {}
		hst = history.Proxy(thm, out)
		for _, it := range its.Get() {
			if it.Id == cmd {
				it.OnActivate(args)
				return
			}
		}
		return
	}
	var err error
	var app *apps.App
	if app, err = apps.New(dis, in, out); err != nil {
		log.Fatal(err)
	}
	stk = stacks.New()
	hst = history.New(tik, thm, 5, foc, msg)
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
