package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/actions"
	"github.com/razshare/frizzante/v2/extensions"
	"github.com/razshare/frizzante/v2/internal/project/lib/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/stores"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/animations"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/args"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/draw"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/input"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/menu"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/ui"
)

//go:embed version.txt
//go:embed internal/project
//go:embed internal/project/.gitignore
//go:embed internal/project/starters/web/.air.toml
//go:embed internal/project/starters
//go:embed internal/project/starters/web
//go:embed internal/project/starters/web/.air.toml
//go:embed internal/project/starters/web/.zed/debug.json
//go:embed internal/project/starters/web/.vscode/launch.json
//go:embed internal/project/starters/web/.vscode/settings.json
//go:embed internal/project/starters/web/.vscode/tasks.json
//go:embed internal/project/starters/term
//go:embed internal/project/starters/term/.zed/debug.json
//go:embed internal/project/starters/term/.vscode/launch.json
//go:embed internal/project/starters/term/.vscode/settings.json
//go:embed internal/project/app/.gitignore
//go:embed internal/project/app/.npmrc
//go:embed internal/project/app/.prettierrc
//go:embed internal/project/app/.prettierignore
var efs embed.FS

//go:embed logo.txt
var l string

func main() {
	type Flags struct {
		Go     *string
		Air    *string
		Bun    *string
		Sqlc   *string
		Yml    *string
		Tags   *string
		Output *string
		Type   *string
	}
	var err error
	var wd string
	if wd, err = os.Getwd(); err != nil {
		log.Fatal(err.Error())
	}
	f := Flags{
		Go:     flag.String("go", fmt.Sprintf("go%s", extensions.Find()), "sets the go binary file location"),
		Air:    flag.String("air", filepath.Join(".gen", "air", fmt.Sprintf("air%s", extensions.Find())), "sets the air binary file location"),
		Bun:    flag.String("bun", filepath.Join(".gen", "bun", fmt.Sprintf("bun%s", extensions.Find())), "sets the bun binary file location"),
		Sqlc:   flag.String("sqlc", filepath.Join(".gen", "sqlc", fmt.Sprintf("sqlc%s", extensions.Find())), "sets the sqlc binary file location"),
		Yml:    flag.String("yaml", "sqlc.yml", "sets a yml configuration file, currently only used by sqlc generators"),
		Tags:   flag.String("tags", "", "sets build tags"),
		Output: flag.String("output", filepath.Join(".gen", "bin"), "sets the output directory of the build process"),
		Type:   flag.String("type", "web", "defines the project type (web,term)"),
	}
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
	cmd := stores.New("")
	ui.Menu("ui", func(sco ui.MenuScope) ui.MenuConfiguration {
		tik := sco.Ticker
		itr := sco.Interactive
		cod := sco.Code
		can := sco.Cancel
		c := sco.Context
		bun := *f.Bun
		sqlc := *f.Sqlc
		air := *f.Air
		ts := *f.Tags
		g := *f.Go
		return ui.MenuConfiguration{
			Logo:  l,
			Theme: t,
			Out:   os.Stdout,
			In:    os.Stdin,
			Alias: func(val string) (id string) {
				switch val {
				case "c":
					id = "create"
				case "v":
					id = "version"
				default:
					id = val
				}
				return
			},
			Init: func(h *history.Component, i *input.Component) []*menu.Item {
				if err = os.Chdir(wd); err != nil {
					h.Failure(err.Error())
				}
				return []*menu.Item{
					{
						Id:          "configure",
						Description: "configures project",
						Render: func() string {
							if cmd.Get() == "configure" {
								return fmt.Sprintf("configuring project...%s", animations.Frame("spinner", tik))
							}
							return "configure"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("configure")
							go tik()
							h.Info("configuring project...")
							if !actions.ConfigureProject(context.Background(), h, ts, g, bun, sqlc, air) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "migrate",
						Description: "migrates database",
						Render: func() string {
							if cmd.Get() == "migrate" {
								return fmt.Sprintf("migrating database...%s", animations.Frame("spinner", tik))
							}
							return "migrate"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("migrate")
							go tik()
							h.Info("migrating database...")
							if !actions.Migrate(context.Background(), h, ts, g, args.Cut(1)...) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "dev",
						Description: "starts development server",
						Render: func() string {
							if cmd.Get() == "dev" {
								return fmt.Sprintf(
									"dev server started...%s %s(press again to stop)%s",
									animations.Frame("spinner/slow", tik),
									draw.Color(t.Hint), draw.Bleach,
								)
							}
							return "dev"
						},
						OnActivate: func() {
							if cmd.Get() == "dev" {
								can()
								cmd.Set("")
								return
							}
							cmd.Set("dev")
							go tik()
							if !actions.Dev(c.Get(), h, air, bun) {
								cod.Set(1)
							}
							cmd.Set("")
							h.Info("dev server stopped")
							go tik()
						},
					},
					{
						Id:          "install",
						Description: "installs packages",
						Render: func() string {
							if cmd.Get() == "install" {
								return fmt.Sprintf("installing packages...%s", animations.Frame("spinner", tik))
							}
							return "install"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("install")
							go tik()
							h.Info("installing packages...")
							if !actions.Install(context.Background(), h, g, bun) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "update",
						Description: "updates packages",
						Render: func() string {
							if cmd.Get() == "update" {
								return fmt.Sprintf("updating packages...%s", animations.Frame("spinner", tik))
							}
							return "update"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("update")
							go tik()
							h.Info("updating packages...")
							if !actions.Update(c.Get(), h, g, bun) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id: "create",
						Description: strings.Join([]string{
							"creates new project; it defaults to a web project",
							"use -type=term to create a terminal project instead",
						}, "\n"),
						Render: func() string {
							if cmd.Get() == "create" {
								return fmt.Sprintf("creating project...%s", animations.Frame("spinner", tik))
							}
							return "create project"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("create")
							go tik()
							h.Info("creating project...")
							var pnm string
							if pnm = args.Get(1); pnm == "" {
								if !itr {
									h.Failure("project name cannot be blank")
									return
								}
								if pnm = i.Text("give the project a name"); pnm == "" {
									h.Failure("project name cannot be empty")
									return
								}
							}
							if !actions.GenerateProject(h, i, efs, []string{}, pnm, *f.Type, itr) {
								cod.Set(1)
							}
							if itr && i.Confirm(fmt.Sprintf("navigate to %s?", pnm)) {
								if err = os.Chdir(filepath.Join(wd, pnm)); err != nil {
									h.Failure(err.Error())
									return
								}
								if wd, err = os.Getwd(); err != nil {
									h.Failure(err.Error())
									return
								}
								h.Success(fmt.Sprintf("working directory is %s", wd))
							}
							go tik()
						},
					},
					{
						Id: "clean",
						Description: strings.Join([]string{
							"removes directories .gen, app/dist, app/node_modules, app/.vite",
							"and files cover.html, cover.out",
						}, "\n"),
						Render: func() string {
							if cmd.Get() == "clean" {
								return fmt.Sprintf("cleaning project...%s", animations.Frame("spinner", tik))
							}
							return "clean"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("clean")
							go tik()
							h.Info("cleaning packages...")
							if !actions.CleanProject(c.Get(), h, *f.Go) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "package",
						Description: "packages app using vite",
						Render: func() string {
							if cmd.Get() == "package" {
								return fmt.Sprintf("packaging project...%s", animations.Frame("spinner", tik))
							}
							return "package"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("package")
							go tik()
							h.Info("packaging project...")
							if !actions.Package(c.Get(), h, bun) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id: "build",
						Description: strings.Join([]string{
							"build project; if app directory is present",
							"it also tries to package it before building",
						}, "\n"),
						Render: func() string {
							if cmd.Get() == "build" {
								return fmt.Sprintf("building project...%s", animations.Frame("spinner", tik))
							}
							return "build"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("build")
							go tik()
							h.Info("building packages...")
							if !actions.Build(context.Background(), h, ts, g, bun, *f.Output) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "prebuild",
						Description: "runs the prebuild checkpoint",
						Render: func() string {
							if cmd.Get() == "prebuild" {
								return fmt.Sprintf("running prebuild checkpoint...%s", animations.Frame("spinner", tik))
							}
							return "prebuild"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("prebuild")
							go tik()
							h.Info("running prebuild checkpoint...")
							if !actions.Prebuild(context.Background(), h, ts, g, args.Cut(1)...) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "postbuild",
						Description: "runs the prebuild postbuild",
						Render: func() string {
							if cmd.Get() == "postbuild" {
								return fmt.Sprintf("running postbuild checkpoint...%s", animations.Frame("spinner", tik))
							}
							return "postbuild"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("postbuild")
							go tik()
							h.Info("running postbuild checkpoint...")
							if !actions.Postbuild(context.Background(), h, ts, g, args.Cut(1)...) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "check",
						Description: "checks for code errors",
						Render: func() string {
							if cmd.Get() == "check" {
								return fmt.Sprintf("checking code...%s", animations.Frame("spinner", tik))
							}
							return "check"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("check")
							go tik()
							h.Info("checking code...")
							if actions.Check(context.Background(), h, g, sqlc, bun) {
								h.Success("code looks fine")
							} else {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "test",
						Description: "runs tests; it currently runs only go tests",
						Render: func() string {
							if cmd.Get() == "test" {
								return fmt.Sprintf("running tests...%s", animations.Frame("spinner", tik))
							}
							return "test"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("test")
							go tik()
							h.Info("running tests...")
							if !actions.Test(c.Get(), h, *f.Go) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:     "assembly/project/inspect",
						Render: func() string { return "inspect assembly project" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("assembly/project/inspect")
							actions.Inspect(c.Get(), h, i, ts, g, bun, itr, args.Cut(1)...)
							go tik()
						},
					},
					{
						Id: "assembly/project/create",
						Description: strings.Join([]string{
							"creates the assembly representation of the main program into .gen/bin/s;",
							"does not build types, migrate or other secondary programs",
						}, "\n"),
						Render: func() string {
							if cmd.Get() == "assembly/project/create" {
								return fmt.Sprintf("creating assembly project... %s", animations.Frame("spinner", tik))
							}
							return "create assembly project"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("assembly/project/create")
							go tik()
							h.Info("creating assembly project...")
							if !actions.Assemble(c.Get(), h, i, ts, g, bun, itr, args.Cut(1)...) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "lock",
						Description: "locks app packages to their current version",
						Render:      func() string { return "lock packages" },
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
						Id:          "generate/migration",
						Description: "generates a new migration file",
						Render:      func() string { return "generate migration" },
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
						Id:          "generate/types",
						Description: "generates typescript type definitions",
						Render:      func() string { return "generate types" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/types")
							if !actions.GenerateType(c.Get(), h, g, ts, args.Cut(1)...) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/schema",
						Description: "generates sql schema",
						Render:      func() string { return "generate schema" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/schema")
							if !actions.GenerateSchema(c.Get(), h, i, sqlc, *f.Yml, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/snapshot",
						Description: "generates snapshot",
						Render: func() string {
							if cmd.Get() == "generate/snapshot" {
								return fmt.Sprintf("generating snapshot...%s", animations.Frame("spinner", tik))
							}
							return "generate snapshot"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/snapshot")
							go tik()
							h.Info("generating snapshot...")
							if !actions.GenerateSnapshot(h, i, args.Get(1), itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/web/makefile",
						Description: "generates makefile for a web project",
						Render:      func() string { return "generate web makefile" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/web/makefile")
							if !actions.GenerateWebMakefile(h, i, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/term/makefile",
						Description: "generates makefile for a terminal project",
						Render:      func() string { return "generate terminal makefile" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/term/makefile")
							if !actions.GenerateTermMakefile(h, i, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/config/air",
						Description: "generates .air.toml configuration",
						Render:      func() string { return "generate air config" },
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
						Id:          "generate/binary/air",
						Description: "generates air binary",
						Render: func() string {
							if cmd.Get() == "generate/binary/air" {
								return fmt.Sprintf("generating air binary...%s", animations.Frame("spinner", tik))
							}
							return "generate air binary"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/binary/air")
							go tik()
							h.Info("generating air binary...")
							if actions.GenerateAir(h, *f.Air) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/binary/sqlc",
						Description: "generates sql binary",
						Render: func() string {
							if cmd.Get() == "generate/binary/sqlc" {
								return fmt.Sprintf("generating sqlc binary...%s", animations.Frame("spinner", tik))
							}
							return "generate sqlc binary"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/binary/sqlc")
							go tik()
							h.Info("generating sqlc binary...")
							if actions.GenerateSqlc(h, sqlc) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/binary/bun",
						Description: "generates bun binary",
						Render: func() string {
							if cmd.Get() == "generate/binary/bun" {
								return fmt.Sprintf("generating bun binary...%s", animations.Frame("spinner", tik))
							}
							return "generate bun binary"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/binary/bun")
							go tik()
							h.Info("generating bun binary...")
							if actions.GenerateBun(h, bun) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/go/web",
						Description: "generates go web package; does not include csr, ssr go packages or app files",
						Render:      func() string { return "generate go web package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/go/web")
							if !actions.GenerateGoWeb(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/app/web",
						Description: "generates app web packages; does not include any go packages",
						Render:      func() string { return "generate app web package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/app/web")
							if !actions.GenerateAppWeb(h, i, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/term",
						Description: "generates term package",
						Render:      func() string { return "generate terminal package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/term")
							if !actions.GenerateTerm(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/databases",
						Description: "generates databases package; currently only comes with sqlite",
						Render:      func() string { return "generate databases package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/databases")
							if !actions.GenerateDatabases(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/files",
						Description: "generates files package",
						Render:      func() string { return "generate files package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/files")
							if !actions.GenerateFiles(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/embeds",
						Description: "generates embeds package",
						Render:      func() string { return "generate embeds package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/embeds")
							if !actions.GenerateEmbeds(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/icons",
						Description: "generates icons package",
						Render:      func() string { return "generate icons package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/icons")
							if !actions.GenerateIcons(c.Get(), h, i, bun, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/svelte/csr",
						Description: "generates svelte csr package for go",
						Render:      func() string { return "generate svelte csr package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/svelte/csr")
							if !actions.GenerateSvelteCsr(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/package/svelte/ssr",
						Description: "generates svelte ssr package for go",
						Render:      func() string { return "generate svelte ssr package" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/package/svelte/ssr")
							if !actions.GenerateSvelteSsr(c.Get(), h, i, g, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/zepto.css",
						Description: "generates zepto.css, a pico-like styling library for the web",
						Render:      func() string { return "generate zepto.css" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/zepto.css")
							if !actions.GenerateZepto(c.Get(), h, i, bun, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "generate/app",
						Description: "generates the app directory",
						Render:      func() string { return "generate app directory" },
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("generate/app")
							if !actions.GenerateApp(h, i, efs, itr) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id:          "format",
						Description: "formats go, js, svelte and sql code",
						Render: func() string {
							if cmd.Get() == "format" {
								return fmt.Sprintf("formatting code %s...", animations.Frame("spinner", tik))
							}
							return "format"
						},
						OnActivate: func() {
							defer cmd.Set("")
							cmd.Set("format")
							go tik()
							h.Info("formatting code...")
							if !actions.Format(c.Get(), h, g, sqlc, bun) {
								cod.Set(1)
							}
							go tik()
						},
					},
					{
						Id: "reset",
						Description: strings.Join([]string{
							"resets frizzante's global cache, which is located at",
							"$HOME/.frizzante by default; configure the location by",
							"setting the FRIZZANTE_HOME environment variable",
						}, "\n"),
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
						Id:     "chdir",
						Render: func() string { return "change directory (cd)" },
						OnActivate: func() {
							var its []fs.DirEntry
							if its, err = os.ReadDir(wd); err != nil {
								h.Failure(err.Error())
								return
							}
							var opts []input.Option
							opts = append(opts, input.Option{Value: "..", Label: ".."})
							for _, it := range its {
								if it.Type() != fs.ModeDir {
									continue
								}
								var fin fs.FileInfo
								if fin, err = it.Info(); err != nil {
									h.Failure(err.Error())
									return
								}
								opts = append(opts, input.Option{
									Value: filepath.Join(wd, it.Name(), string(filepath.Separator)),
									Label: fin.Name(),
								})
							}
							if to := i.SingleChoice("where to?", opts); to == ".." {
								wd = filepath.Dir(wd)
							} else {
								wd = to
							}
							h.Info(fmt.Sprintf("navigating to %s...", wd))
							if err = os.Chdir(wd); err != nil {
								h.Failure(err.Error())
								return
							}
							h.Success(fmt.Sprintf("working directory is %s", wd))
						},
					},
					{
						Id:          "pwd",
						Description: "gets the current working directory",
						Render:      func() string { return "working directory" },
						OnActivate: func() {
							if wd, err = os.Getwd(); err != nil {
								log.Fatal(err.Error())
							}
							h.Info(wd)
						},
					},
					{
						Id: "history",
						Description: strings.Join([]string{
							"focuses the history component; works only in tui mode",
							"otherwise it does nothing",
						}, "\n"),
						Render: func() string { return "history" },
						OnActivate: func() {
							if h.Ignore() {
								return
							}
							h.Focus()
							go tik()
						},
					},
					{
						Id:          "version",
						Description: "shows the binary version",
						Render:      func() string { return "version" },
						OnActivate: func() {
							if !actions.Version(h, efs) {
								cod.Set(1)
							}
							go tik()
						},
					},
				}
			},
		}
	})
}
