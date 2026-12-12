//go:build alpha

package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/razshare/frizzante/v2/cli/extensions"
	"github.com/razshare/frizzante/v2/cli/program"
	"github.com/razshare/frizzante/v2/cli/program/logo"
	"github.com/razshare/frizzante/v2/cli/program/menu"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/colors"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/apps"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/histories"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/libraries"
	flag "github.com/spf13/pflag"
)

//go:embed logo.txt
//go:embed version
//go:embed internal/project/.vscode/launch.json
//go:embed internal/project/.vscode/tasks.json
//go:embed internal/project/.zed/debug.json
//go:embed internal/project/app/lib
//go:embed internal/project/app/public
//go:embed internal/project/app/.gitignore
//go:embed internal/project/app/.npmrc
//go:embed internal/project/app/.prettierignore
//go:embed internal/project/app/.prettierrc
//go:embed internal/project/app/app.client.ts
//go:embed internal/project/app/app.server.ts
//go:embed internal/project/app/bun.lock
//go:embed internal/project/app/eslint.config.js
//go:embed internal/project/app/exports.client.ts
//go:embed internal/project/app/exports.server.ts
//go:embed internal/project/app/index.html
//go:embed internal/project/app/package.json
//go:embed internal/project/app/svelte.config.js
//go:embed internal/project/app/tsconfig.json
//go:embed internal/project/app/vite.config.ts
//go:embed internal/project/lib
//go:embed internal/project/migrate
//go:embed internal/project/types
//go:embed internal/project/.air.toml
//go:embed internal/project/.gitignore
//go:embed internal/project/LICENSE
//go:embed internal/project/main.go
//go:embed internal/project/makefile
//go:embed internal/project/queries.sql
//go:embed internal/project/README.md
//go:embed internal/project/schema.sql
//go:embed internal/project/sqlc.yaml
var efs embed.FS

var in = os.Stdin
var out = os.Stdout
var theme = console.Theme{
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
var flags = program.Flags{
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

func main() {
	var err error
	var app *apps.App
	var builder strings.Builder
	var history histories.History
	var library libraries.Library
	if app, err = apps.New(in, out); err != nil {
		log.Fatal(err)
	}
	libraries.Add(&library, logo.Component(theme))
	libraries.Add(&library, histories.Component(&history, theme))
	libraries.Add(&library, menu.Component(app.Dispatcher, &library, &history, theme, efs))
	defer apps.Stop(app)
	for event := <-app.Dispatcher; !events.Is(event, console.CtrlC); event = <-app.Dispatcher {
		builder.Reset()
		var stacks [][]*libraries.Component
		library.Mutex.Lock()
		items := library.Items
		library.Mutex.Unlock()
		for index, component := range items {
			if component.Mode == libraries.ComponentModeDefault || index == 0 {
				stack := make([]*libraries.Component, 1)
				stack[0] = component
				stacks = append(stacks, stack)
			} else if component.Mode == libraries.ComponentModeStack {
				stacks[index-1] = append(stacks[index-1], component)
			}
		}
		for _, components := range stacks {
			if counter := len(components); counter == 0 {
				continue
			} else {
				component := components[counter-1]
				builder.WriteString(component.Render(event))
			}
		}
		apps.Render(app, builder.String())
	}
}
