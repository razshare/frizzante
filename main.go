package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/razshare/frizzante/v2/actions"
	"github.com/razshare/frizzante/v2/animations"
	"github.com/razshare/frizzante/v2/apps"
	"github.com/razshare/frizzante/v2/args"
	"github.com/razshare/frizzante/v2/colors"
	"github.com/razshare/frizzante/v2/commands"
	"github.com/razshare/frizzante/v2/components"
	"github.com/razshare/frizzante/v2/console"
	"github.com/razshare/frizzante/v2/draw"
	"github.com/razshare/frizzante/v2/events"
	"github.com/razshare/frizzante/v2/extensions"
	"github.com/razshare/frizzante/v2/history"
	"github.com/razshare/frizzante/v2/input"
	"github.com/razshare/frizzante/v2/keys"
	"github.com/razshare/frizzante/v2/layouts/stacks"
	"github.com/razshare/frizzante/v2/logo"
	"github.com/razshare/frizzante/v2/menu"
	"github.com/razshare/frizzante/v2/stores"
	"github.com/razshare/frizzante/v2/workspaces"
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
var stk *stacks.Stack
var h *history.Component
var intr bool

func alias(val string) (id string) {
	switch val {
	case "c":
		id = "create"
	case "v":
		id = "version"
	default:
		id = val
	}
	return
}

func main() {
	in := os.Stdin
	out := os.Stdout
	thm := console.Theme{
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
	type Flags struct {
		Go           *string
		Air          *string
		Bun          *string
		Sqlc         *string
		SqlcYaml     *string
		Tags         *string
		Database     *string
		DatabaseType *string
		Context      *string
		Output       *string
		Incremental  *bool
	}
	f := Flags{
		Go:           flag.String("go", fmt.Sprintf("go%s", extensions.Find()), "sets the go binary file location"),
		Air:          flag.String("air", filepath.Join(".gen", "air", fmt.Sprintf("air%s", extensions.Find())), "sets the air binary file location"),
		Bun:          flag.String("bun", filepath.Join(".gen", "bun", fmt.Sprintf("bun%s", extensions.Find())), "sets the bun binary file location"),
		Sqlc:         flag.String("sqlc", filepath.Join(".gen", "sqlc", fmt.Sprintf("sqlc%s", extensions.Find())), "sets the sqlc binary file location"),
		SqlcYaml:     flag.String("sqlc-yaml", "", "sets the sqlc configuration file location"),
		Tags:         flag.String("tags", "", "sets build tags"),
		Database:     flag.String("database", "", "sets the database connection string; used for running migrations and snapshots"),
		DatabaseType: flag.String("database-type", "", "sets the type of database to use; currently only sqlite is supported"),
		Context:      flag.String("context", "js", "sets the context; used with <frizzante add>; currently only \"js\" context is supported"),
		Output:       flag.String("output", filepath.Join(".gen", "bin"), "sets the output directory of the build process"),
		Incremental:  flag.Bool("incremental", false, "enables incremental mode for svelte-check"),
	}
	ctxv, can := context.WithCancel(context.Background())
	defer can()
	fil := "•"
	wdt := 73
	cod := stores.New(0)
	wrk := workspaces.New()
	foc := stores.New("")
	dis := make(chan events.Event, 1)
	tik := func() { events.Tick(dis) }
	cmd := stores.New("")
	i := input.New(tik, thm, fil, wdt)
	c := stores.New(ctxv)
	l := logo.New(thm)
	its := []*menu.Item{
		{
			Id: "configure",
			Render: func() string {
				if cmd.Get() == "configure" {
					return fmt.Sprintf("configuring project...%s", animations.Frame("spinner", tik))
				}
				return "configure"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("configure")
				if !actions.ConfigureProject(context.Background(), h, *f.Tags, *f.Go, *f.Bun, *f.Air) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "migrate",
			Render: func() string {
				if cmd.Get() == "migrate" {
					return fmt.Sprintf("migrating database...%s", animations.Frame("spinner", tik))
				}
				return "migrate"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("migrate")
				if !actions.Migrate(context.Background(), h, *f.Tags, *f.Go, args.Cut(1)...) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "dev",
			Render: func() string {
				if cmd.Get() == "dev" {
					return fmt.Sprintf(
						"dev server started...%s %s(press again to stop)%s",
						animations.Frame("spinner/slow", tik),
						draw.Color(thm.Hint), draw.Bleach,
					)
				}
				return "dev"
			},
			OnActivate: func() {
				if cmd.Get() == "dev" {
					can()
					ctxv, can = context.WithCancel(context.Background())
					c.Set(ctxv)
					cmd.Set("")
					return
				}
				cmd.Set("dev")
				if !actions.Dev(c.Get(), h, *f.Air, *f.Bun, efs) {
					cod.Set(1)
				}
				cmd.Set("")
				h.Info("dev server stopped")
				go tik()
			},
		},
		{
			Id: "install",
			Render: func() string {
				if cmd.Get() == "install" {
					return fmt.Sprintf("installing packages...%s", animations.Frame("spinner", tik))
				}
				return "install"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("install")
				if !actions.Install(context.Background(), h, *f.Go, *f.Bun) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "update",
			Render: func() string {
				if cmd.Get() == "update" {
					return fmt.Sprintf("updating packages...%s", animations.Frame("spinner", tik))
				}
				return "update"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("update")
				if !actions.Update(c.Get(), h, *f.Go, *f.Bun) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "create",
			Render: func() string {
				if cmd.Get() == "create" {
					return fmt.Sprintf("creating project...%s", animations.Frame("spinner", tik))
				}
				return "create project"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("create")
				var pnm string
				if pnm = args.Get(1); pnm == "" {
					if !intr {
						h.Failure("project name cannot be blank")
						return
					}
					if pnm = i.Text("give the project a name"); pnm == "" {
						h.Failure("project name cannot be empty")
						return
					}
				}
				if !actions.GenerateProject(h, i, efs, []string{}, pnm, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "clean",
			Render: func() string {
				if cmd.Get() == "clean" {
					return fmt.Sprintf("cleaning project...%s", animations.Frame("spinner", tik))
				}
				return "clean"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("clean")
				if !actions.CleanProject(c.Get(), h, *f.Go) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "package",
			Render: func() string {
				if cmd.Get() == "package" {
					return fmt.Sprintf("packaging project...%s", animations.Frame("spinner", tik))
				}
				return "package"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("package")
				if !actions.Package(c.Get(), h, *f.Bun) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "build",
			Render: func() string {
				if cmd.Get() == "build" {
					return fmt.Sprintf("building project...%s", animations.Frame("spinner", tik))
				}
				return "build"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("build")
				if !actions.Build(context.Background(), h, *f.Tags, *f.Go, *f.Bun, *f.Output) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "prebuild",
			Render: func() string {
				if cmd.Get() == "prebuild" {
					return fmt.Sprintf("running prebuild checkpoint...%s", animations.Frame("spinner", tik))
				}
				return "prebuild"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("prebuild")
				if !actions.Prebuild(context.Background(), h, *f.Tags, *f.Go, args.Cut(1)...) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "postbuild",
			Render: func() string {
				if cmd.Get() == "postbuild" {
					return fmt.Sprintf("running postbuild checkpoint...%s", animations.Frame("spinner", tik))
				}
				return "postbuild"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("postbuild")
				if !actions.Postbuild(context.Background(), h, *f.Tags, *f.Go, args.Cut(1)...) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "check",
			Render: func() string {
				if cmd.Get() == "check" {
					return fmt.Sprintf("checking code...%s", animations.Frame("spinner", tik))
				}
				return "check"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("check")
				h.Info("checking code...")
				if actions.Check(context.Background(), h, *f.Go, *f.Bun, *f.Incremental) {
					h.Success("code looks fine")
				} else {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "test",
			Render: func() string {
				if cmd.Get() == "test" {
					return fmt.Sprintf("running tests...%s", animations.Frame("spinner", tik))
				}
				return "test"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("test")
				if !actions.Test(c.Get(), h, *f.Go) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "lock",
			Render: func() string { return "lock packages" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("lock")
				if !actions.LockPackages(h) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/migration",
			Render: func() string { return "generate migration" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/migration")
				if !actions.GenerateMigration(h) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/types",
			Render: func() string { return "generate types" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/types")
				if !actions.GenerateType(c.Get(), h, *f.Go, *f.Tags, args.Cut(1)...) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/schema",
			Render: func() string { return "generate schema" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/schema")
				if !actions.GenerateSchema(c.Get(), h, i, *f.Sqlc, *f.SqlcYaml, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/snapshot",
			Render: func() string { return "generate snapshot" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/snapshot")
				if !actions.GenerateSnapshot(h, i, args.Get(1), intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/makefile",
			Render: func() string { return "generate makefile" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/makefile")
				if !actions.GenerateMakefile(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/config/air",
			Render: func() string { return "generate air config" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/config/air")
				if !actions.GenerateAirConfig(h, efs) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/binary/air",
			Render: func() string { return "generate air binary" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/binary/air")
				if actions.GenerateAir(h, *f.Air) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/binary/sqlc",
			Render: func() string { return "generate sqlc binary" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/binary/sqlc")
				if actions.GenerateSqlc(h, *f.Sqlc) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/binary/bun",
			Render: func() string { return "generate bun binary" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/binary/bun")
				if actions.GenerateBun(h, *f.Bun) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/web",
			Render: func() string { return "generate web package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/web")
				if !actions.GenerateWeb(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/databases",
			Render: func() string { return "generate databases package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/databases")
				if !actions.GenerateDatabases(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/files",
			Render: func() string { return "generate files package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/files")
				if !actions.GenerateFiles(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/embeds",
			Render: func() string { return "generate embeds package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/embeds")
				if !actions.GenerateEmbeds(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/icons",
			Render: func() string { return "generate icons package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/icons")
				if !actions.GenerateIcons(c.Get(), h, i, *f.Bun, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/csr",
			Render: func() string { return "generate csr package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/csr")
				if !actions.GenerateCsr(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/package/ssr",
			Render: func() string { return "generate ssr package" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/package/ssr")
				if !actions.GenerateSsr(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "generate/app",
			Render: func() string { return "generate app directory" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("generate/app")
				if !actions.GenerateApp(h, i, efs, intr) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id: "format",
			Render: func() string {
				if cmd.Get() == "format" {
					return fmt.Sprintf("formatting code %s...", animations.Frame("spinner", tik))
				}
				return "format"
			},
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("format")
				if !actions.Format(c.Get(), h, *f.Go, *f.Bun) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "reset",
			Render: func() string { return "reset" },
			OnActivate: func() {
				defer cmd.Set("")
				cmd.Set("reset")
				if !actions.Reset(h) {
					cod.Set(1)
				}
				go tik()
			},
		},
		{
			Id:     "history",
			Render: func() string { return "history" },
			OnActivate: func() {
				if h.Ignore() {
					return
				}
				foc.Set("history")
				go tik()
			},
		},
		{
			Id:     "version",
			Render: func() string { return "version" },
			OnActivate: func() {
				defer foc.Set("")
				foc.Set("version")
				if !actions.Version(h, efs) {
					cod.Set(1)
				}
				go tik()
			},
		},
	}
	flag.Parse()
	args.Parse()
	if args.Get(0) == "ui" {
		intr = true
		var err error
		var app *apps.App
		if app, err = apps.New(dis, in, out); err != nil {
			log.Fatal(err)
		}
		stk = stacks.New()
		h = history.New("history", "history", tik, thm, foc, fil, wdt, 5)
		m := menu.New("menu", "menu", tik, thm, foc, fil, wdt, 5, its)
		foc.Subscribe(func(val string) {
			if val == "" {
				foc.Set("menu")
			}
		})
		animations.Register("pointer", 1*time.Second, "▶", "▷")
		animations.Register("spinner", 300*time.Millisecond, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
		animations.Register("spinner/slow", 2*time.Second, "⯌ ", "⯏ ", "⯎ ", "⯍ ")
		workspaces.Append(wrk, &components.Component{
			Update: func(ev events.Event) {
				if events.Is(ev, keys.CtrlC) {
					can()
					commands.Group.Wait()
					apps.Stop(app)
					os.Exit(0)
				}
			},
		})
		workspaces.Append(wrk, &l.Component)
		workspaces.Append(wrk, &h.Component)
		workspaces.Append(wrk, &m.Component)
		workspaces.Append(wrk, &i.Component)
		apps.Start(app, dis, wrk, stk.Layout)
		apps.Stop(app)
		return
	}
	sig, stp := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL)
	defer stp()
	tik = func() {}
	h = history.Proxy(thm, out)
	for _, it := range its {
		if it != nil && it.Id == alias(args.Get(0)) {
			var group sync.WaitGroup
			group.Go(func() {
				<-sig.Done()
				can()
				commands.Group.Wait()
				os.Exit(0)
			})
			if it.OnActivate != nil {
				it.OnActivate()
			}
			os.Exit(cod.Get())
		}
	}
	flag.PrintDefaults()
	println("  ui")
	println("        enters tui mode")
	println("  create <project name>")
	println("        creates a new project")
	println("  configure")
	println("        configures project")
	println("  migrate")
	println("        migrates database")
	return
}
