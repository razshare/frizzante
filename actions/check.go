package actions

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/commands"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Check(
	c context.Context,
	h *history.Component,
	g, sqlc, bun string, incr bool,
) (ok bool) {
	var xbun bool
	var xsqlc bool
	if _, err := exec.LookPath(bun); err == nil {
		xbun = true
	}
	if _, err := exec.LookPath(sqlc); err == nil {
		xsqlc = true
	}
	h.Info("checking go code...")
	if !commands.Run(c, h, "", os.Environ(), g, "vet", "./...") {
		h.Failure("go code check failed")
		return
	}
	if xsqlc && (files.IsFile("queries.sql") || files.IsFile("schema.sql") || files.IsFile("sqlc.yml")) {
		h.Info("checking sql code...")
		if !commands.Run(c, h, "", os.Environ(), sqlc, "vet") {
			h.Failure("sql code check failed")
			return
		}
	}
	if xbun && files.IsDirectory("app") {
		h.Info("checking js code...")
		if !commands.Run(c, h, "app", os.Environ(), bun, "x", "eslint") {
			h.Failure("js code check failed")
			return
		}
		var d []byte
		var err error
		if d, err = os.ReadFile(filepath.Join("app", "package.json")); err != nil {
			return
		}
		type DevDependencies struct {
			SvelteCheck string `json:"svelte-check"`
		}
		type PackageJson struct {
			DevDependencies DevDependencies `json:"devDependencies"`
		}
		var pkg PackageJson
		if err = json.Unmarshal(d, &pkg); err != nil {
			return
		}
		var args []string
		if args = []string{"x", "svelte-check", "--tsconfig=./tsconfig.json"}; incr {
			args = append(args, "--incremental")
		}
		if pkg.DevDependencies.SvelteCheck != "" {
			h.Info("checking svelte code...")
			if !commands.Run(c, h, "app", os.Environ(), bun, args...) {
				h.Failure("svelte code check failed")
				return
			}
		}
	}
	ok = true
	return
}
